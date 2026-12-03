package cli

import (
	"fmt"

	"ator/internal/connector"
	"github.com/spf13/cobra"
)

type marketplaceProfile struct {
	ID, Name, Provider, Model, BaseURL, Type string
	Tags                                     []string `json:"tags"`
}

var marketplaceProfiles = []marketplaceProfile{
	{ID: "qwen2.5-coder-7b", Name: "Qwen2.5 Coder 7B", Provider: "native", Model: "qwen2.5-coder-7b-instruct-q4_k_m.gguf", Type: "local", Tags: []string{"coding", "tool calling", "CPU/GPU"}},
	{ID: "qwen2.5-3b-instruct", Name: "Qwen2.5 3B Instruct", Provider: "native", Model: "qwen2.5-3b-instruct-q4_k_m.gguf", Type: "local", Tags: []string{"general", "lightweight", "CPU/GPU"}},
	{ID: "openai-gpt-4o-mini", Name: "GPT-4o mini", Provider: "openai", Model: "gpt-4o-mini", BaseURL: "https://api.openai.com/v1", Type: "cloud", Tags: []string{"fast", "tools", "JSON"}},
	{ID: "anthropic-sonnet", Name: "Claude Sonnet", Provider: "anthropic", Model: "claude-sonnet-4-20250514", Type: "cloud", Tags: []string{"reasoning", "coding"}},
	{ID: "vertex-gemini-flash", Name: "Gemini Flash", Provider: "gcp-vertex", Model: "gemini-2.0-flash", Type: "cloud", Tags: []string{"multimodal", "fast"}},
	{ID: "aws-bedrock-llama", Name: "Llama 3.1 8B", Provider: "aws-bedrock", Model: "meta.llama3-1-8b-instruct-v1:0", Type: "cloud", Tags: []string{"private", "AWS"}},
}

func marketplaceCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "marketplace", Aliases: []string{"catalog"}, Short: "Browse approved model profiles and configure connectors"}
	list := &cobra.Command{Use: "list", Short: "List available model profiles", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error { return output(c, marketplaceProfiles) }}
	var secretRef, name string
	configure := &cobra.Command{Use: "configure <profile>", Short: "Create a connector from a marketplace profile", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		var p *marketplaceProfile
		for i := range marketplaceProfiles {
			if marketplaceProfiles[i].ID == a[0] {
				p = &marketplaceProfiles[i]
				break
			}
		}
		if p == nil {
			return invalid(fmt.Errorf("marketplace profile %q not found", a[0]))
		}
		if p.Provider == "native" {
			return invalid(fmt.Errorf("%s is a local model; use ator model pull and ator model load", p.Name))
		}
		if secretRef == "" {
			return invalid(fmt.Errorf("--secret-ref is required for cloud profiles"))
		}
		if name == "" {
			name = p.ID
		}
		if err := connector.Upsert(*home, connector.Config{Name: name, Provider: p.Provider, Model: p.Model, BaseURL: p.BaseURL, SecretRef: secretRef, Enabled: true, Capabilities: []string{"tool-calling", "json-output"}}); err != nil {
			return invalid(err)
		}
		return output(c, map[string]any{"profile": p.ID, "connector": name, "configured": true})
	}}
	configure.Flags().StringVar(&secretRef, "secret-ref", "", "Secret Manager name")
	configure.Flags().StringVar(&name, "name", "", "Connector name (defaults to profile id)")
	root.AddCommand(list, configure)
	return root
}
