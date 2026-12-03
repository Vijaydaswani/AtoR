package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ator/internal/control"
	workspacecatalog "ator/internal/workspace"
	"github.com/spf13/cobra"
)

var workspaceNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

func workspaceCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "workspace", Aliases: []string{"project"}, Short: "Create and inspect isolated AToR workspaces"}
	create := &cobra.Command{Use: "create <name>", Short: "Create a project workspace", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		name := strings.TrimSpace(a[0])
		if !workspaceNamePattern.MatchString(name) {
			return invalid(fmt.Errorf("workspace name must start with a letter and contain only lowercase letters, numbers, and hyphens"))
		}
		path := filepath.Join(*home, "workspaces", name)
		if _, err := os.Stat(path); err == nil {
			return invalid(fmt.Errorf("workspace already exists: %s", name))
		} else if !os.IsNotExist(err) {
			return err
		}
		homePath := filepath.Join(path, ".ator")
		for _, dir := range []string{"agents", "data", "runs"} {
			if err := os.MkdirAll(filepath.Join(homePath, dir), 0755); err != nil {
				return err
			}
		}
		manifest := fmt.Sprintf("apiVersion: ator.dev/v1alpha1\nkind: Workspace\nmetadata:\n  name: %s\nspec:\n  root: .\n  agentDirectory: agents\n  dataDirectory: data\n  runDirectory: runs\n  mcpDirectory: .ator/mcp\n  registryDirectory: .ator/registry\n", name)
		if err := os.WriteFile(filepath.Join(homePath, "ator.workspace.yaml"), []byte(manifest), 0644); err != nil {
			return err
		}
		readme := fmt.Sprintf("# %s\n\nThis is an isolated AToR workspace. AToR components live under `.ator/`, including agents, project data, models, services, and run history.\n\nStart the local console from this directory with:\n\n```bash\nator serve\n```\n", name)
		if err := os.WriteFile(filepath.Join(path, "README.md"), []byte(readme), 0644); err != nil {
			return err
		}
		if err := workspacecatalog.Register(name, path); err != nil {
			return err
		}
		return output(c, map[string]string{"name": name, "path": path, "home": filepath.Join(path, ".ator")})
	}}
	init := &cobra.Command{Use: "init", Short: "Initialize the current directory as a project workspace", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		name := filepath.Base(root)
		name = strings.ToLower(strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
				return r
			}
			return '-'
		}, name))
		name = strings.Trim(name, "-")
		if name == "" || !workspaceNamePattern.MatchString(name) {
			return invalid(fmt.Errorf("directory name cannot become a workspace name; use workspace create <name>"))
		}
		homePath := filepath.Join(root, ".ator")
		for _, dir := range []string{"agents", "data", "runs"} {
			if err := os.MkdirAll(filepath.Join(homePath, dir), 0755); err != nil {
				return err
			}
		}
		manifest := fmt.Sprintf("apiVersion: ator.dev/v1alpha1\nkind: Workspace\nmetadata:\n  name: %s\nspec:\n  root: .\n  agentDirectory: agents\n  dataDirectory: data\n  runDirectory: runs\n  mcpDirectory: .ator/mcp\n  registryDirectory: .ator/registry\n", name)
		if err := os.WriteFile(filepath.Join(homePath, "ator.workspace.yaml"), []byte(manifest), 0644); err != nil {
			return err
		}
		if err := workspacecatalog.Register(name, root); err != nil {
			return err
		}
		return output(c, map[string]string{"name": name, "path": root, "home": filepath.Join(root, ".ator")})
	}}
	use := &cobra.Command{Use: "use <name-or-path>", Aliases: []string{"switch"}, Short: "Switch the active workspace in the root AToR service", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		target := strings.TrimSpace(a[0])
		var root string
		for _, entry := range workspacecatalog.List() {
			if entry.Name == target || entry.Path == target {
				root = entry.Path
				break
			}
		}
		if root == "" {
			return invalid(fmt.Errorf("workspace is not registered: %s (run ator workspace init there)", target))
		}
		u, _ := os.UserHomeDir()
		client, err := control.Connect(filepath.Join(u, ".ator", "service"))
		if err != nil {
			return err
		}
		var out map[string]string
		if err = client.Do(c.Context(), "POST", "/api/workspace/switch", map[string]string{"path": root}, &out); err != nil {
			return err
		}
		return output(c, map[string]string{"workspace": root, "status": "active"})
	}}
	var purge bool
	remove := &cobra.Command{Use: "delete <name-or-path>", Aliases: []string{"remove"}, Short: "Remove a workspace from the AToR catalog", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		target := strings.TrimSpace(a[0])
		var root string
		for _, entry := range workspacecatalog.List() {
			if entry.Name == target || entry.Path == target {
				root = entry.Path
				break
			}
		}
		if root == "" {
			return invalid(fmt.Errorf("workspace is not registered: %s", target))
		}
		if err := workspacecatalog.Unregister(root); err != nil {
			return err
		}
		if purge {
			if err := os.RemoveAll(root); err != nil {
				return err
			}
		}
		return output(c, map[string]any{"workspace": root, "removed": true, "purged": purge})
	}}
	remove.Flags().BoolVar(&purge, "purge", false, "also delete the project directory from disk")
	list := &cobra.Command{Use: "list", Short: "List registered project workspaces", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		registered := workspacecatalog.List()
		if len(registered) > 0 {
			return output(c, registered)
		}
		base := filepath.Join(*home, "workspaces")
		entries, err := os.ReadDir(base)
		if os.IsNotExist(err) {
			return output(c, []any{})
		}
		if err != nil {
			return err
		}
		rows := make([]map[string]string, 0, len(entries))
		for _, entry := range entries {
			if !entry.IsDir() || !workspaceNamePattern.MatchString(entry.Name()) {
				continue
			}
			rows = append(rows, map[string]string{"name": entry.Name(), "path": filepath.Join(base, entry.Name()), "home": filepath.Join(base, entry.Name(), ".ator")})
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i]["name"] < rows[j]["name"] })
		return output(c, rows)
	}}
	path := &cobra.Command{Use: "path <name>", Short: "Print a workspace path", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		name := strings.TrimSpace(a[0])
		if !workspaceNamePattern.MatchString(name) {
			return invalid(fmt.Errorf("invalid workspace name: %s", name))
		}
		workspace := filepath.Join(*home, "workspaces", name)
		if _, err := os.Stat(workspace); err != nil {
			if os.IsNotExist(err) {
				return invalid(fmt.Errorf("workspace does not exist: %s", name))
			}
			return err
		}
		_, err := fmt.Fprintln(c.OutOrStdout(), workspace)
		return err
	}}
	root.AddCommand(create, init, use, remove, list, path)
	return root
}
