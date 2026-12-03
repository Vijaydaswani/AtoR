package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ator/internal/artifact"
	"ator/internal/service"
	"ator/internal/spec"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
	"oras.land/oras-go/v2/content/oci"
)

type serviceFile struct {
	Services map[string]struct {
		service.Config `yaml:",inline"`
		Build          string       `yaml:"build"`
		Task           string       `yaml:"task"`
		Intent         *spec.Intent `yaml:"intent"`
	} `yaml:"services"`
}

func readServiceFile(path string) (serviceFile, error) {
	var v serviceFile
	f, err := os.Open(path)
	if err != nil {
		return v, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64<<10+1))
	if err != nil {
		return v, err
	}
	if len(b) > 64<<10 {
		return v, fmt.Errorf("agent.yaml exceeds 64 KiB")
	}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err = d.Decode(&v); err != nil {
		return v, err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return v, fmt.Errorf("expected one YAML document")
	}
	if len(v.Services) == 0 || len(v.Services) > 64 {
		return v, fmt.Errorf("agent.yaml needs between 1 and 64 named services")
	}
	for name, s := range v.Services {
		if (s.Build == "") == (s.Reference == "") {
			return v, fmt.Errorf("%s: provide exactly one of build or agent", name)
		}
		if len(s.Task) > 8000 {
			return v, fmt.Errorf("%s: task exceeds 8000 bytes", name)
		}
	}
	return v, nil
}
func removeSnapshot(items []service.Snapshot, name string) []service.Snapshot {
	out := items[:0]
	for _, item := range items {
		if item.Name != name {
			out = append(out, item)
		}
	}
	return out
}

func upCommand(home *string) *cobra.Command {
	var file string
	var runTasks bool
	c := &cobra.Command{Use: "up", Short: "Build and start the named services in agent.yaml", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		file, err := filepath.Abs(file)
		if err != nil {
			return err
		}
		group, err := readServiceFile(file)
		if err != nil {
			return invalid(err)
		}
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		var existing []service.Snapshot
		if err = client.Do(c.Context(), "GET", "/api/services", nil, &existing); err != nil {
			return err
		}
		names := []string{}
		for name := range group.Services {
			names = append(names, name)
		}
		sort.Strings(names)
		configs := map[string]service.Config{}
		digests := map[string]string{}
		// Resolve every package before changing running services. Existing names
		// are never silently repointed to a rebuilt tag or different permissions.
		for _, name := range names {
			entry := group.Services[name]
			conf := entry.Config
			conf.Name = name
			if conf.Model == "" {
				conf.Model = "native"
			}
			if entry.Build != "" {
				path := entry.Build
				if !filepath.IsAbs(path) {
					path = filepath.Join(filepath.Dir(file), path)
				}
				conf.Reference, err = prepareAgent(c.Context(), *home, path, entry.Intent)
				if err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
			}
			for i, mount := range conf.Mounts {
				if !filepath.IsAbs(mount.Host) {
					mount.Host = filepath.Join(filepath.Dir(file), mount.Host)
				}
				conf.Mounts[i] = mount
			}
			err = artifact.WithCache(*home, func(s *oci.Store) error {
				d, e := s.Resolve(c.Context(), conf.Reference)
				if e != nil {
					return e
				}
				if _, e = artifact.Read(c.Context(), s, d); e != nil {
					return e
				}
				digests[name] = d.Digest.String()
				return nil
			})
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			configs[name] = conf
			for _, old := range existing {
				if old.Name != name {
					continue
				}
				a, _ := json.Marshal(old.Config)
				b, _ := json.Marshal(conf)
				if bytes.Equal(a, b) && old.Digest == digests[name] {
					continue
				}
				// `up` is the declarative deployment command: replace an older
				// definition instead of forcing users to discover and remove it
				// manually. A running task is stopped before removal.
				_ = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/stop", struct{}{}, nil)
				if err = client.Do(c.Context(), "DELETE", "/api/services/"+url.PathEscape(name), nil, nil); err != nil {
					return fmt.Errorf("%s: cannot replace existing service: %w", name, err)
				}
				existing = removeSnapshot(existing, name)
				break
			}
		}
		result := []service.Snapshot{}
		tasks := []service.Task{}
		for _, name := range names {
			var current *service.Snapshot
			for _, old := range existing {
				if old.Name == name {
					copy := old
					current = &copy
					break
				}
			}
			var v service.Snapshot
			if current == nil {
				err = client.Do(c.Context(), "POST", "/api/services", configs[name], &v)
				if err != nil && strings.Contains(err.Error(), "already exists") {
					_ = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/stop", struct{}{}, nil)
					if removeErr := client.Do(c.Context(), "DELETE", "/api/services/"+url.PathEscape(name), nil, nil); removeErr != nil {
						err = fmt.Errorf("cannot replace stale service: %w", removeErr)
					} else {
						err = client.Do(c.Context(), "POST", "/api/services", configs[name], &v)
					}
				}
			} else if current.Status == "STOPPED" {
				err = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/start", struct{}{}, &v)
			} else {
				v = *current
			}
			if err != nil {
				return fmt.Errorf("%s: %w (earlier services remain available; rerun up after fixing this service)", name, err)
			}
			result = append(result, v)
			if task := group.Services[name].Task; runTasks && task != "" {
				var t service.Task
				err = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/tasks", map[string]string{"task": task}, &t)
				if err != nil {
					return fmt.Errorf("%s task: %w", name, err)
				}
				tasks = append(tasks, t)
			}
		}
		if jsonOutput(c) {
			return output(c, map[string]any{"services": result, "tasks": tasks})
		}
		for _, v := range result {
			fmt.Fprintf(c.OutOrStdout(), "%-18s %-12s %s\n", v.Name, v.Status, v.Reference)
		}
		if len(tasks) > 0 {
			fmt.Fprintf(c.OutOrStdout(), "%d tasks submitted; follow progress with ator ps and ator logs -f <service>.\n", len(tasks))
		}
		return nil
	}}
	c.Flags().StringVarP(&file, "file", "f", "agent.yaml", "Service group manifest")
	c.Flags().BoolVar(&runTasks, "run-tasks", false, "Submit each declared task once (each invocation submits again)")
	return c
}
