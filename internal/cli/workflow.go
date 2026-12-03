package cli

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func workflowCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "workflow", Short: "Inspect workspace workflow runs"}
	history := &cobra.Command{Use: "history", Aliases: []string{"list"}, Short: "List workflow history", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		b, err := os.ReadFile(filepath.Join(*home, "workflow-runs.json"))
		if os.IsNotExist(err) {
			return output(c, []any{})
		}
		if err != nil {
			return err
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			return invalid(err)
		}
		return output(c, v)
	}}
	root.AddCommand(history)
	return root
}
