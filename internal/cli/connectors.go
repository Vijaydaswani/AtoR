package cli

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"ator/internal/connector"
	"ator/internal/secrets"
	"github.com/spf13/cobra"
)

func connectorsCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "connector", Aliases: []string{"connectors"}, Short: "Manage cloud model service connectors"}
	list := &cobra.Command{Use: "list", Short: "List configured connectors", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		v, err := connector.List(*home)
		if err != nil {
			return err
		}
		return output(c, v)
	}}
	var provider, model, baseURL, secretRef string
	add := &cobra.Command{Use: "add <name>", Short: "Configure a connector using a named secret", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		err := connector.Upsert(*home, connector.Config{Name: a[0], Provider: provider, Model: model, BaseURL: baseURL, SecretRef: secretRef, Enabled: true, Capabilities: []string{"tool-calling", "json-output"}})
		if err != nil {
			return invalid(err)
		}
		return output(c, map[string]any{"name": a[0], "saved": true})
	}}
	add.Flags().StringVar(&provider, "provider", "openai", "Provider: openai, anthropic, azure-openai, gcp-vertex, aws-bedrock, or custom")
	add.Flags().StringVar(&model, "model", "", "Provider model identifier")
	add.Flags().StringVar(&baseURL, "base-url", "", "OpenAI-compatible base URL")
	add.Flags().StringVar(&secretRef, "secret-ref", "", "Secret Manager name")
	remove := &cobra.Command{Use: "delete <name>", Aliases: []string{"remove"}, Short: "Remove a connector", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		if err := connector.Remove(*home, a[0]); err != nil {
			return invalid(err)
		}
		return output(c, map[string]any{"name": a[0], "deleted": true})
	}}
	health := &cobra.Command{Use: "health", Short: "Check configured connector endpoints", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		items, err := connector.List(*home)
		if err != nil {
			return err
		}
		vault := secrets.New(*home)
		password := c.Flags().Lookup("password").Value.String()
		if password == "" {
			password = os.Getenv("ATOR_VAULT_PASSWORD")
		}
		if password != "" {
			_ = vault.Unlock(password)
		}
		out := map[string]any{}
		for _, item := range items {
			row := map[string]any{"name": item.Name, "healthy": false, "status": "unavailable"}
			if item.BaseURL == "" {
				row["error"] = "base URL is not configured"
				out[item.Name] = row
				continue
			}
			req, _ := http.NewRequestWithContext(c.Context(), http.MethodGet, strings.TrimRight(item.BaseURL, "/")+"/models", nil)
			if item.SecretRef != "" && vault.Unlocked() {
				if token, e := vault.Get(item.SecretRef); e == nil {
					req.Header.Set("Authorization", "Bearer "+token)
				}
			}
			started := time.Now()
			resp, e := http.DefaultClient.Do(req)
			row["latencyMs"] = time.Since(started).Milliseconds()
			if e != nil {
				row["error"] = e.Error()
			} else {
				resp.Body.Close()
				row["healthy"] = resp.StatusCode >= 200 && resp.StatusCode < 300
				if row["healthy"].(bool) {
					row["status"] = "connected"
				} else {
					row["status"] = "error"
					row["error"] = fmt.Sprintf("provider returned HTTP %d", resp.StatusCode)
				}
			}
			out[item.Name] = row
		}
		return output(c, out)
	}}
	var password string
	health.Flags().StringVar(&password, "password", "", "Vault password (or ATOR_VAULT_PASSWORD)")
	root.AddCommand(list, add, remove, health)
	return root
}
