package cli

import (
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"ator/internal/engine"
	"ator/internal/service"
	"ator/internal/workflow"
	"github.com/spf13/cobra"
)

func readWorkflowFile(path string) (workflow.Manifest, error) { return workflow.Load(path) }

// pipelineCommand runs declared stages serially against the same workspace.
// A failed stage stops the pipeline and preserves the evidence from earlier stages.
func pipelineCommand() *cobra.Command {
	var file string
	run := &cobra.Command{Use: "run", Short: "Run the declared agent pipeline in order", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		path, err := absFile(file)
		if err != nil {
			return err
		}
		manifest, err := readWorkflowFile(path)
		if err != nil {
			return invalid(err)
		}
		stages := manifest.Stages()
		if len(stages) == 0 {
			return invalid(fmt.Errorf("workflow.yaml does not declare pipeline stages"))
		}
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		type stageResult struct {
			Agent  string         `json:"agent"`
			Task   string         `json:"taskId"`
			Status string         `json:"status"`
			Result *engine.Result `json:"result,omitempty"`
			Error  string         `json:"error,omitempty"`
		}
		results := make([]stageResult, 0, len(stages))
		completed := map[string]string{}
		pending := append([]workflow.Stage(nil), stages...)
		for len(pending) > 0 {
			progress := false
			for i := 0; i < len(pending); i++ {
				stage := pending[i]
				ready := true
				for _, dep := range stage.Needs {
					if completed[dep] != "SUCCEEDED" {
						ready = false
						break
					}
				}
				if !ready {
					continue
				}
				progress = true
				pending = append(pending[:i], pending[i+1:]...)
				i--
				var task service.Task
				attempts := stage.Retry + 1
				for attempt := 0; attempt < attempts; attempt++ {
					err = client.Do(c.Context(), "POST", "/api/services/"+url.PathEscape(stage.Agent)+"/tasks", map[string]string{"task": stage.Task}, &task)
					if err != nil {
						return fmt.Errorf("pipeline %s: %w", stage.Agent, err)
					}
					for task.Status == "QUEUED" || task.Status == "RUNNING" {
						select {
						case <-c.Context().Done():
							return c.Context().Err()
						case <-time.After(500 * time.Millisecond):
						}
						var current service.Task
						if err = client.Do(c.Context(), "GET", "/api/service-tasks/"+url.PathEscape(task.ID), nil, &current); err != nil {
							return err
						}
						task = current
					}
					if task.Status == "SUCCEEDED" {
						break
					}
				}
				item := stageResult{Agent: stage.Agent, Task: task.ID, Status: task.Status, Result: task.Result, Error: task.Error}
				results = append(results, item)
				completed[stage.ID] = task.Status
				if task.Status != "SUCCEEDED" && !stage.ContinueOnError {
					return output(c, map[string]any{"status": "FAILED", "stages": results})
				}
			}
			if !progress {
				return invalid(fmt.Errorf("workflow has unresolved dependencies or a cycle"))
			}
		}
		return output(c, map[string]any{"status": "SUCCEEDED", "stages": results})
	}}
	run.Flags().StringVarP(&file, "file", "f", "workflow.yaml", "Workflow manifest")
	root := &cobra.Command{Use: "pipeline", Short: "Run declarative multi-agent workflows"}
	root.AddCommand(run)
	return root
}

func absFile(path string) (string, error) { return filepath.Abs(path) }
