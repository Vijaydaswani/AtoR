package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"ator/internal/artifact"
	"ator/internal/control"
	"ator/internal/engine"
	"ator/internal/inference"
	"ator/internal/model"
	"ator/internal/service"
	"ator/internal/spec"
	"ator/internal/store"
	"github.com/spf13/cobra"
	"oras.land/oras-go/v2/content/oci"
)

func jsonOutput(c *cobra.Command) bool { v, _ := c.Flags().GetBool("json"); return v }
func savedServices(home string) ([]service.Snapshot, error) {
	db, err := store.Open(home)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err = db.InitServices(); err != nil {
		return nil, err
	}
	records, err := db.ServiceRecords()
	if err != nil {
		return nil, err
	}
	out := []service.Snapshot{}
	for _, b := range records {
		var v service.Snapshot
		if err = json.Unmarshal(b, &v); err != nil {
			return nil, err
		}
		if v.Status != "STOPPED" {
			v.Status = "RUNTIME_DOWN"
		}
		out = append(out, v)
	}
	return out, nil
}
func psCommand(home *string) *cobra.Command {
	var all, runs bool
	c := &cobra.Command{Use: "ps", Short: "Show named agent services and their live status", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		if runs {
			db, err := store.Open(*home)
			if err != nil {
				return err
			}
			defer db.Close()
			v, err := db.Runs()
			if err != nil {
				return err
			}
			return output(c, v)
		}
		var rows []service.Snapshot
		client, err := connectRuntime()
		if err == nil {
			err = client.Do(c.Context(), "GET", "/api/services", nil, &rows)
		}
		if err != nil {
			fmt.Fprintln(c.ErrOrStderr(), "Runtime offline; showing saved service state.")
			rows, err = savedServices(*home)
			if err != nil {
				return err
			}
		}
		filtered := []service.Snapshot{}
		for _, v := range rows {
			if all || v.Status != "STOPPED" {
				filtered = append(filtered, v)
			}
		}
		if jsonOutput(c) {
			return output(c, filtered)
		}
		w := tabwriter.NewWriter(c.OutOrStdout(), 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "SERVICE ID\tNAME\tAGENT\tSTATUS\tCOMPLETED\tFAILED\tLAST RUN")
		for _, v := range filtered {
			last := v.LastStatus
			if last == "" {
				last = "—"
			}
			fmt.Fprintf(w, "%.12s\t%s\t%s\t%s\t%d\t%d\t%s\n", v.ID, v.Name, v.Reference, v.Status, v.Completed, v.Failed, last)
		}
		return w.Flush()
	}}
	c.Flags().BoolVarP(&all, "all", "a", false, "Include stopped services")
	c.Flags().BoolVar(&runs, "runs", false, "Show recent individual runs as JSON")
	return c
}
func serviceActionCommand(home *string, action string) *cobra.Command {
	return &cobra.Command{Use: action + " <service> [service...]", Short: strings.Title(action) + " named services", Args: cobra.MinimumNArgs(1), RunE: func(c *cobra.Command, a []string) error {
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		for _, name := range a {
			path := "/api/services/" + url.PathEscape(name) + "/" + action
			method := "POST"
			if action == "rm" {
				path = "/api/services/" + url.PathEscape(name)
				method = "DELETE"
			}
			var v any
			if err = client.Do(c.Context(), method, path, struct{}{}, &v); err != nil {
				return err
			}
			if jsonOutput(c) {
				if err = output(c, v); err != nil {
					return err
				}
			} else {
				fmt.Fprintln(c.OutOrStdout(), name)
			}
		}
		return nil
	}}
}
func logsCommand(home *string) *cobra.Command {
	var follow bool
	var tail int
	c := &cobra.Command{Use: "logs <service-or-run-id>", Short: "Read or follow durable, content-redacted service logs", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		if tail < 0 || tail > 1000 {
			return invalid(fmt.Errorf("--tail must be between 0 and 1000"))
		}
		db, err := store.Open(*home)
		if err != nil {
			return err
		}
		defer db.Close()
		if err = db.InitServices(); err != nil {
			return err
		}
		records, err := db.ServiceRecords()
		if err != nil {
			return err
		}
		id := ""
		for _, b := range records {
			var v service.Snapshot
			if err = json.Unmarshal(b, &v); err != nil {
				return err
			}
			if v.Name == a[0] || v.ID == a[0] {
				id = v.ID
				break
			}
		}
		cursor := 0
		first := true
		for {
			var events []store.Event
			if id != "" {
				limit := -1
				if first {
					limit = tail
					if tail == 0 {
						limit = 1
					}
				}
				events, err = db.ServiceEvents(id, cursor, limit)
			} else {
				events, err = db.Events(a[0])
				if first && len(events) == 0 {
					return invalid(fmt.Errorf("service or run not found"))
				}
				if first && len(events) > tail {
					if tail == 0 {
						cursor = events[len(events)-1].Seq
						events = nil
					} else {
						events = events[len(events)-tail:]
					}
				}
			}
			if err != nil {
				return err
			}
			for _, e := range events {
				if e.Seq <= cursor {
					continue
				}
				cursor = e.Seq
				if first && tail == 0 {
					continue
				}
				if jsonOutput(c) {
					if err = json.NewEncoder(c.OutOrStdout()).Encode(e); err != nil {
						return err
					}
				} else {
					if _, err = fmt.Fprintf(c.OutOrStdout(), "%s %-10s %s\n", e.Time, e.Type, e.Payload); err != nil {
						return err
					}
				}
			}
			first = false
			if !follow {
				return nil
			}
			select {
			case <-c.Context().Done():
				return nil
			case <-time.After(300 * time.Millisecond):
			}
		}
	}}
	c.Flags().BoolVarP(&follow, "follow", "f", false, "Follow new log entries until Ctrl+C")
	c.Flags().IntVar(&tail, "tail", 100, "Initial log lines (0–1000)")
	return c
}
func prepareAgent(ctx context.Context, home, reference string, intent *spec.Intent) (string, error) {
	st, err := os.Stat(reference)
	if err != nil || !st.IsDir() {
		return reference, nil
	}
	p, err := spec.Load(reference)
	if err != nil {
		return "", err
	}
	if intent != nil {
		p.Manifest.Spec.Intent = *intent
	}
	ref := p.Manifest.Metadata.Name + ":" + p.Manifest.Metadata.Version
	err = artifact.WithCache(home, func(s *oci.Store) error { _, e := artifact.Build(ctx, s, p, ref); return e })
	return ref, err
}
func detachService(c *cobra.Command, home, ref, name, selection, base, modelFile string, cloud bool, caps, mounts, grants []string, timeout time.Duration, maxTokens int, task string) error {
	if name == "" || selection == "" {
		return invalid(fmt.Errorf("--detach requires --name and --model"))
	}
	if timeout < 0 || timeout%time.Second != 0 {
		return invalid(fmt.Errorf("service timeout must be a nonnegative whole number of seconds"))
	}
	client, err := connectRuntime()
	if err != nil {
		return err
	}
	ref, err = prepareAgent(c.Context(), home, ref, nil)
	if err != nil {
		return err
	}
	conf := service.Config{Name: name, Reference: ref, Model: selection, BaseURL: base, AllowCloud: cloud, Capabilities: caps, Grants: grants, TimeoutSeconds: int(timeout / time.Second), MaxTokens: maxTokens}
	for _, mount := range mounts {
		p := strings.Split(mount, ":")
		if len(p) != 3 || p[2] != "ro" {
			return invalid(fmt.Errorf("mount must be <host>:<guest>:ro"))
		}
		host, err := filepath.Abs(p[0])
		if err != nil {
			return err
		}
		conf.Mounts = append(conf.Mounts, engine.Mount{Host: host, Guest: p[1]})
	}
	if modelFile != "" {
		if selection != "native" {
			return invalid(fmt.Errorf("--model-file requires native model"))
		}
		tools := false
		for _, cap := range caps {
			tools = tools || cap == "tool-calling"
		}
		if err = loadSharedModel(c, client, modelFile, tools); err != nil {
			return err
		}
	}
	var v service.Snapshot
	if err = client.Do(c.Context(), "POST", "/api/services", conf, &v); err != nil {
		return err
	}
	if task != "" {
		var t service.Task
		if err = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/tasks", map[string]string{"task": task}, &t); err != nil {
			return err
		}
	}
	return output(c, v)
}
func execService(c *cobra.Command, home, name, initial string) error {
	client, err := connectRuntime()
	if err != nil {
		return err
	}
	var v service.Snapshot
	if err = client.Do(c.Context(), "GET", "/api/services/"+url.PathEscape(name), nil, &v); err != nil {
		return err
	}
	history := []model.Message{}
	send := func(text string) error {
		var t service.Task
		if err := client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(name)+"/tasks", map[string]any{"task": text, "history": history}, &t); err != nil {
			return err
		}
		for t.Status == "QUEUED" || t.Status == "RUNNING" {
			select {
			case <-c.Context().Done():
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = client.Do(ctx, "POST", "/api/service-tasks/"+t.ID+"/cancel", struct{}{}, nil)
				return c.Context().Err()
			case <-time.After(200 * time.Millisecond):
			}
			if err := client.Do(c.Context(), "GET", "/api/service-tasks/"+t.ID, nil, &t); err != nil {
				return err
			}
		}
		if t.Status != "SUCCEEDED" {
			return fmt.Errorf("task %s: %s", t.Status, t.Error)
		}
		if t.Result == nil {
			return fmt.Errorf("task has no result")
		}
		b, err := json.Marshal(t.Result.Output)
		if err != nil {
			return err
		}
		history = append(history, model.Message{Role: "user", Content: text}, model.Message{Role: "assistant", Content: string(b)})
		return output(c, t.Result)
	}
	if initial != "" {
		return send(initial)
	}
	fmt.Fprintln(c.ErrOrStderr(), "Connected to service", name, "· /exit to detach · /reset clears this conversation")
	lines := make(chan string)
	finished := make(chan error, 1)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		sc := bufio.NewScanner(c.InOrStdin())
		sc.Buffer(make([]byte, 4096), 8001)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-stop:
				return
			}
		}
		finished <- sc.Err()
	}()
	for {
		fmt.Fprint(c.ErrOrStderr(), "\nyou> ")
		select {
		case <-c.Context().Done():
			return c.Context().Err()
		case err := <-finished:
			return err
		case line := <-lines:
			line = strings.TrimSpace(line)
			if line == "/exit" || line == "/quit" {
				return nil
			}
			if line == "/reset" {
				history = nil
				continue
			}
			if line != "" {
				if err := send(line); err != nil {
					fmt.Fprintln(c.ErrOrStderr(), "Error:", err)
				}
			}
		}
	}
}
func loadSharedModel(c *cobra.Command, client *control.Client, path string, toolCalling bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	var state struct {
		Inference inference.State
		Jobs      []struct{ ID, Status, Error string }
	}
	if err = client.Do(c.Context(), "GET", "/api/state", nil, &state); err != nil {
		return err
	}
	if state.Inference.Status == "READY" {
		if state.Inference.Path == abs && state.Inference.ToolCalling == toolCalling {
			return nil
		}
		return fmt.Errorf("another model is loaded; unload it before replacing it")
	}
	var job struct{ ID string }
	if err = client.Do(c.Context(), "POST", "/api/models/start", map[string]any{"path": abs, "toolCalling": toolCalling}, &job); err != nil {
		return err
	}
	for {
		select {
		case <-c.Context().Done():
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = client.Do(ctx, "POST", "/api/jobs/"+job.ID+"/cancel", struct{}{}, nil)
			return c.Context().Err()
		case <-time.After(300 * time.Millisecond):
		}
		if err = client.Do(c.Context(), "GET", "/api/state", nil, &state); err != nil {
			return err
		}
		for _, j := range state.Jobs {
			if j.ID == job.ID && j.Status != "RUNNING" {
				if j.Status != "SUCCEEDED" {
					return fmt.Errorf("model load failed: %s", j.Error)
				}
				return nil
			}
		}
	}
}
func addRuntimeModelCommands(root *cobra.Command, home *string) {
	var toolCalling bool
	load := &cobra.Command{Use: "load <gguf-path>", Short: "Load one model into the shared runtime", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		if err = loadSharedModel(c, client, a[0], toolCalling); err != nil {
			return err
		}
		fmt.Fprintln(c.OutOrStdout(), "Model ready")
		return nil
	}}
	load.Flags().BoolVar(&toolCalling, "tool-calling", false, "Declare model support for tool calling")
	root.AddCommand(load, &cobra.Command{Use: "unload", Short: "Unload the shared runtime model", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		return client.Do(c.Context(), "POST", "/api/models/stop", struct{}{}, nil)
	}})
}
