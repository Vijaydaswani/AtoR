package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ator"
	"ator/internal/artifact"
	"ator/internal/control"
	"ator/internal/conversation"
	"ator/internal/engine"
	"ator/internal/hub"
	"ator/internal/inference"
	"ator/internal/model"
	"ator/internal/registry"
	"ator/internal/spec"
	"ator/internal/store"
	"github.com/gofrs/flock"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/spf13/cobra"
	"oras.land/oras-go/v2/content/oci"
)

var Version = "0.1.4"

func invalid(err error) error {
	if err == nil {
		return nil
	}
	return &engine.Error{Code: 2, Err: err}
}
func output(c *cobra.Command, v any) error {
	e := json.NewEncoder(c.OutOrStdout())
	e.SetIndent("", "  ")
	return e.Encode(v)
}
func exact(n int) cobra.PositionalArgs {
	return func(c *cobra.Command, a []string) error { return invalid(cobra.ExactArgs(n)(c, a)) }
}
func withCache(home string, fn func(*oci.Store) error) error {
	return artifact.WithCache(home, fn)
}

// defaultHome keeps the common workspace workflow local to the project. A
// workspace created by `ator workspace create` carries ator.workspace.yaml;
// when commands are run from that directory, its .ator directory is the
// runtime home automatically. ATOR_HOME and --home remain available for
// running a workspace from anywhere or selecting a different one.
func defaultHome() string {
	if home := os.Getenv("ATOR_HOME"); home != "" {
		return home
	}
	if cwd, err := os.Getwd(); err == nil {
		// Resolve the nearest workspace marker so commands work from any
		// subdirectory of a project.
		for dir := cwd; ; dir = filepath.Dir(dir) {
			if _, err := os.Stat(filepath.Join(dir, "ator.workspace.yaml")); err == nil {
				// Prefer the new local name, while retaining .ator workspaces
				// created by earlier AToR versions.
				if _, err := os.Stat(filepath.Join(dir, "ator")); err == nil {
					return filepath.Join(dir, "ator")
				}
				return filepath.Join(dir, ".ator")
			}
			if _, err := os.Stat(filepath.Join(dir, ".ator", "ator.workspace.yaml")); err == nil {
				return filepath.Join(dir, ".ator")
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
		// An uninitialized directory must not create a second project runtime.
		// The console is a user-level service; initialize a project explicitly
		// with `ator workspace init` before expecting project-local state.
		u, _ := os.UserHomeDir()
		if u != "" {
			return filepath.Join(u, ".ator")
		}
		return filepath.Join(cwd, ".ator")
	}
	u, _ := os.UserHomeDir()
	return filepath.Join(u, ".ator")
}

// serviceHome is the control-plane location for the single user-level AToR
// service. Workspace state remains project-local, but clients must all connect
// to this one service so switching workspaces never requires another server.
func rootServiceHome() string {
	u, err := os.UserHomeDir()
	if err != nil || u == "" {
		return filepath.Join(defaultHome(), "service")
	}
	return filepath.Join(u, ".ator", "service")
}

func connectRuntime() (*control.Client, error) {
	return control.Connect(rootServiceHome())
}

func New() *cobra.Command {
	home := defaultHome()
	root := &cobra.Command{Use: "ator", Short: "AToR — Agent-to-Runtime", Version: Version, SilenceUsage: true, SilenceErrors: true}
	root.Run = func(c *cobra.Command, _ []string) {
		printBanner(c.OutOrStdout())
		_ = c.Help()
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, e error) error { return invalid(e) })
	root.PersistentFlags().StringVar(&home, "home", home, "AToR cache and state directory (or ATOR_HOME)")
	root.PersistentFlags().Bool("json", false, "Machine-readable ps/logs output (artifact commands always use JSON)")
	root.AddCommand(mcpCommand(&home))
	root.AddCommand(secretsCommand(&home))
	root.AddCommand(connectorsCommand(&home))
	root.AddCommand(workflowCommand(&home))
	root.AddCommand(marketplaceCommand(&home))
	root.AddCommand(workspaceCommand(&home))
	var template string
	init := &cobra.Command{Use: "init <directory>", Short: "Create an agent package from a template", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		if template != "assistant" && template != "doc-analyzer" {
			return invalid(fmt.Errorf("choose assistant or doc-analyzer template"))
		}
		if _, err := os.Lstat(a[0]); !os.IsNotExist(err) {
			return invalid(fmt.Errorf("destination must not exist"))
		}
		name := filepath.Base(filepath.Clean(a[0]))
		if strings.ContainsAny(name, " ._") {
			return invalid(fmt.Errorf("use a lowercase hyphenated agent name"))
		}
		files := map[string][]byte{}
		err := fs.WalkDir(ator.Templates, "agents/"+template, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			b, e := ator.Templates.ReadFile(p)
			if e != nil {
				return e
			}
			if strings.HasSuffix(p, "Agentfile.yaml") {
				b = []byte(strings.Replace(string(b), "name: "+template, "name: "+name, 1))
			}
			files[strings.TrimPrefix(p, "agents/"+template+"/")] = b
			return nil
		})
		if err != nil {
			return err
		}
		if _, err = spec.Parse(files); err != nil {
			return invalid(err)
		}
		if err = os.Mkdir(a[0], 0755); err != nil {
			return err
		}
		for p, b := range files {
			dst := filepath.Join(a[0], p)
			if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return err
			}
			if err = os.WriteFile(dst, b, 0644); err != nil {
				return err
			}
		}
		return output(c, map[string]string{"directory": a[0], "name": name})
	}}
	init.Flags().StringVar(&template, "template", "doc-analyzer", "Starter template: assistant or doc-analyzer")
	root.AddCommand(init)
	root.AddCommand(&cobra.Command{Use: "validate <directory>", Short: "Validate an Agentfile and its package files", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		p, err := spec.Load(a[0])
		if err != nil {
			return invalid(err)
		}
		return output(c, p.Manifest)
	}})
	var tag string
	build := &cobra.Command{Use: "build <directory>", Short: "Build a deterministic OCI agent artifact", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		p, err := spec.Load(a[0])
		if err != nil {
			return invalid(err)
		}
		ref := tag
		if ref == "" {
			ref = p.Manifest.Metadata.Name + ":" + p.Manifest.Metadata.Version
		}
		return withCache(home, func(s *oci.Store) error {
			d, err := artifact.Build(c.Context(), s, p, ref)
			if err != nil {
				return err
			}
			return output(c, map[string]any{"reference": ref, "descriptor": d})
		})
	}}
	build.Flags().StringVarP(&tag, "tag", "t", "", "Local or registry reference")
	root.AddCommand(build)
	root.AddCommand(&cobra.Command{Use: "inspect <reference>", Short: "Inspect a cached agent and its requested permissions", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		return withCache(home, func(s *oci.Store) error {
			d, err := s.Resolve(c.Context(), a[0])
			if err != nil {
				return err
			}
			p, err := artifact.Read(c.Context(), s, d)
			if err != nil {
				return err
			}
			return output(c, map[string]any{"digest": d.Digest, "signature": "unverified", "manifest": p.Manifest})
		})
	}})
	root.AddCommand(&cobra.Command{Use: "list", Short: "List cached agent references", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		return withCache(home, func(s *oci.Store) error {
			tags := []string{}
			if err := s.Tags(c.Context(), "", func(v []string) error { tags = append(tags, v...); return nil }); err != nil {
				return err
			}
			return output(c, tags)
		})
	}})
	for _, verb := range []string{"push", "pull"} {
		var plain bool
		cmd := &cobra.Command{Use: verb + " <registry/repository:tag>", Short: strings.Title(verb) + " an agent through OCI Distribution", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
			if strings.HasPrefix(a[0], "hf://") {
				return invalid(fmt.Errorf("Hugging Face agent imports are not implemented; use ator model pull for model files"))
			}
			return withCache(home, func(s *oci.Store) error {
				var d v1.Descriptor
				var err error
				if verb == "push" {
					d, err = artifact.Push(c.Context(), s, a[0], plain, os.Getenv("ATOR_REGISTRY_TOKEN"))
				} else {
					d, err = artifact.Pull(c.Context(), s, a[0], plain, os.Getenv("ATOR_REGISTRY_TOKEN"))
				}
				if err != nil {
					return &engine.Error{Code: 5, Err: err}
				}
				return output(c, d)
			})
		}}
		cmd.Flags().BoolVar(&plain, "plain-http", false, "Use HTTP for a loopback development registry")
		root.AddCommand(cmd)
	}
	root.AddCommand(runCommand(&home, false), runCommand(&home, true))
	root.AddCommand(psCommand(&home), logsCommand(&home), upCommand(&home), pipelineCommand())
	for _, action := range []string{"start", "stop", "restart", "rm"} {
		root.AddCommand(serviceActionCommand(&home, action))
	}
	root.AddCommand(registryCommand(&home), modelCommand(&home))
	root.AddCommand(policyCommand(&home))
	root.AddCommand(rootServiceCommand())
	root.AddCommand(uiCommand(&home))
	root.AddCommand(engineCommand(&home), chatCommand(&home))
	return root
}

func runCommand(home *string, interactive bool) *cobra.Command {
	var task, selection, base, modelFile string
	var mounts, grants, caps []string
	var timeout time.Duration
	var maxTokens int
	var allowCloud bool
	var detached bool
	var serviceName string
	verb, description := "run", "Execute an agent using AToR's foreground engine"
	if interactive {
		verb = "exec"
		description = "Open an interactive agent conversation with explicit tool grants"
	}
	c := &cobra.Command{Use: verb + " <directory-or-reference>", Short: description, Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		if interactive && selection == "" {
			return execService(c, *home, a[0], task)
		}
		if detached {
			return detachService(c, *home, a[0], serviceName, selection, base, modelFile, allowCloud, caps, mounts, grants, timeout, maxTokens, task)
		}
		if (!interactive && task == "") || selection == "" {
			return invalid(fmt.Errorf("--task and --model are required"))
		}
		var provider model.Provider
		switch {
		case selection == "native":
			m := inference.New(c.Context(), *home)
			defer m.Stop()
			toolCalling := false
			for _, cap := range caps {
				if cap == "tool-calling" {
					toolCalling = true
				}
			}
			if err := m.Start(c.Context(), modelFile, toolCalling); err != nil {
				return err
			}
			p, err := m.Provider()
			if err != nil {
				return err
			}
			provider = p
		case selection == "fixture/document-reader":
			provider = model.Fixture{}
		case strings.HasPrefix(selection, "openai/"):
			p, err := model.NewHTTP(base, os.Getenv("ATOR_MODEL_API_KEY"), strings.TrimPrefix(selection, "openai/"), allowCloud, caps)
			if err != nil {
				return invalid(err)
			}
			provider = p
		default:
			return invalid(fmt.Errorf("choose native, fixture/document-reader, or openai/<model>"))
		}
		var p *spec.Package
		var digest string
		if st, err := os.Stat(a[0]); err == nil && st.IsDir() {
			p, err = spec.Load(a[0])
			if err != nil {
				return invalid(err)
			}
			err = withCache(*home, func(s *oci.Store) error {
				d, e := artifact.Build(c.Context(), s, p, p.Manifest.Metadata.Name+":"+p.Manifest.Metadata.Version)
				digest = d.Digest.String()
				return e
			})
			if err != nil {
				return err
			}
		} else {
			err = withCache(*home, func(s *oci.Store) error {
				d, e := s.Resolve(c.Context(), a[0])
				if e != nil {
					return e
				}
				digest = d.Digest.String()
				p, e = artifact.Read(c.Context(), s, d)
				return e
			})
			if err != nil {
				return err
			}
		}
		bound := []engine.Mount{}
		for _, m := range mounts {
			parts := strings.Split(m, ":")
			if len(parts) != 3 || parts[2] != "ro" {
				return invalid(fmt.Errorf("mount must be <host>:<guest>:ro"))
			}
			bound = append(bound, engine.Mount{Host: parts[0], Guest: parts[1]})
		}
		s, err := store.Open(*home)
		if err != nil {
			return err
		}
		defer s.Close()
		e := engine.Engine{Store: s}
		opts := engine.Options{Task: task, Digest: digest, Mounts: bound, Grants: grants, Timeout: timeout, MaxTokens: maxTokens, PolicyHome: *home, OnEvent: func(kind string, v any) { b, _ := json.Marshal(v); fmt.Fprintln(c.ErrOrStderr(), kind+": "+string(b)) }}
		if interactive {
			broker, err := engine.NewBroker(p, bound, grants)
			if err != nil {
				return err
			}
			broker.Close()
			session := conversation.New("terminal", p.Manifest.Metadata.Name, provider, &e, p, opts)
			return interact(c, session, task)
		}
		r, err := e.Run(c.Context(), p, provider, opts)
		if err != nil {
			return err
		}
		return output(c, r)
	}}
	f := c.Flags()
	if !interactive {
		f.BoolVarP(&detached, "detach", "d", false, "Create a named service in the running AToR runtime")
		f.StringVar(&serviceName, "name", "", "Service name for --detach")
	}
	f.StringVar(&task, "task", "", "Task for the agent")
	f.StringVar(&selection, "model", "", "Explicit model: native, fixture/document-reader, or openai/<model>")
	f.StringVar(&modelFile, "model-file", "", "Downloaded GGUF path for --model native")
	f.StringVar(&base, "base-url", "", "OpenAI-compatible base URL ending in /v1")
	f.BoolVar(&allowCloud, "allow-cloud", false, "Consent to send task and tool results to a remote model")
	f.StringSliceVar(&caps, "model-capabilities", nil, "Operator-declared endpoint capabilities: tool-calling,json-output")
	f.StringArrayVar(&mounts, "mount", nil, "Grant a read-only directory: <host>:<guest>:ro")
	f.StringSliceVar(&grants, "allow-tool", nil, "Grant package-requested tool names")
	f.DurationVar(&timeout, "timeout", 0, "Restrict the package timeout")
	f.IntVar(&maxTokens, "max-tokens", 0, "Restrict the package token budget")
	return c
}

func registryCommand(home *string) *cobra.Command {
	var listen, dir string
	root := &cobra.Command{Use: "registry", Short: "AToR registry service"}
	c := &cobra.Command{Use: "serve", Short: "Run AToR's loopback-only development registry", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		h, _, err := net.SplitHostPort(listen)
		if err != nil {
			return invalid(err)
		}
		ip := net.ParseIP(h)
		if ip == nil || !ip.IsLoopback() {
			return invalid(fmt.Errorf("development registry must bind a numeric loopback address"))
		}
		if dir == "" {
			dir = filepath.Join(*home, "registry")
		}
		if err = os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		lock := flock.New(filepath.Join(dir, "registry.lock"))
		ok, err := lock.TryLock()
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("registry directory is already in use")
		}
		defer lock.Unlock()
		ln, err := net.Listen("tcp", listen)
		if err != nil {
			return err
		}
		defer ln.Close()
		srv := &http.Server{Handler: registry.New(dir), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
		finished := make(chan struct{})
		defer close(finished)
		go func() {
			select {
			case <-c.Context().Done():
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = srv.Shutdown(ctx)
			case <-finished:
			}
		}()
		fmt.Fprintln(c.ErrOrStderr(), "AToR development registry listening on", ln.Addr())
		err = srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}}
	c.Flags().StringVar(&listen, "listen", "127.0.0.1:5000", "Loopback address")
	c.Flags().StringVar(&dir, "data", "", "Registry data directory")
	root.AddCommand(c)
	return root
}

func modelCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "model", Short: "Manage model artifacts"}
	addRuntimeModelCommands(root, home)
	var revision string
	var files []string
	var maxBytes int64
	c := &cobra.Command{Use: "pull <hf://owner/repository>", Short: "Download selected, pinned Hugging Face model files", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		r, err := hub.New(os.Getenv("HF_TOKEN")).Pull(c.Context(), *home, a[0], revision, files, maxBytes)
		if err != nil {
			return &engine.Error{Code: 5, Err: err}
		}
		return output(c, r)
	}}
	c.Flags().StringVar(&revision, "revision", "main", "Branch, tag, or full commit (resolved once)")
	c.Flags().StringArrayVar(&files, "file", nil, "Exact file to download; repeat for multiple files")
	c.Flags().Int64Var(&maxBytes, "max-bytes", 512<<20, "Maximum total download bytes")
	root.AddCommand(c, &cobra.Command{Use: "list", Short: "List model download receipts", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		r, err := hub.List(*home)
		if err != nil {
			return err
		}
		return output(c, r)
	}})
	return root
}
