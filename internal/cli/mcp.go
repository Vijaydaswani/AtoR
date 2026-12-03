package cli

import (
	"ator/internal/mcp"
	"github.com/spf13/cobra"
	"strings"
)

func mcpCommand(home *string) *cobra.Command {
	cmd := &cobra.Command{Use: "mcp", Short: "Manage remote MCP servers"}
	cmd.AddCommand(&cobra.Command{Use: "list", Short: "List configured MCP servers", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		v, err := mcp.List(*home)
		if err != nil {
			return invalid(err)
		}
		return output(c, v)
	}})
	var url, transport, authEnv, secretRef, tools string
	add := &cobra.Command{Use: "add <name>", Short: "Configure a remote MCP server", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		var allowed []string
		if tools != "" {
			allowed = splitComma(tools)
		}
		if err := mcp.Add(*home, mcp.Server{Name: a[0], URL: url, Transport: transport, AuthEnv: authEnv, SecretRef: secretRef, AllowedTools: allowed}); err != nil {
			return invalid(err)
		}
		return output(c, map[string]string{"name": a[0], "status": "configured"})
	}}
	add.Flags().StringVar(&url, "url", "", "Remote MCP URL")
	add.Flags().StringVar(&transport, "transport", "streamable-http", "MCP transport")
	add.Flags().StringVar(&authEnv, "auth-env", "", "Environment variable containing the bearer token")
	add.Flags().StringVar(&secretRef, "secret-ref", "", "Named secret in the AToR Secret Manager")
	add.Flags().StringVar(&tools, "allow-tools", "", "Comma-separated tool names")
	cmd.AddCommand(add)
	cmd.AddCommand(&cobra.Command{Use: "remove <name>", Short: "Remove a configured MCP server", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		if err := mcp.Remove(*home, a[0]); err != nil {
			return invalid(err)
		}
		return output(c, map[string]string{"name": a[0], "status": "removed"})
	}})
	return cmd
}

func splitComma(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
