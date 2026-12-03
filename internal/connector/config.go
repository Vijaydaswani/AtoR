package connector

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Config stores connection metadata only. Secrets are referenced by environment
// variable name and are never written to the workspace.
type Config struct {
	Name         string   `json:"name"`
	Provider     string   `json:"provider"`
	BaseURL      string   `json:"baseURL"`
	Model        string   `json:"model"`
	SecretRef    string   `json:"secretRef"`
	Capabilities []string `json:"capabilities,omitempty"`
	Enabled      bool     `json:"enabled"`
}

func file(home string) string { return filepath.Join(home, "connectors.json") }
func List(home string) ([]Config, error) {
	b, e := os.ReadFile(file(home))
	if os.IsNotExist(e) {
		return []Config{}, nil
	}
	if e != nil {
		return nil, e
	}
	var v []Config
	if e = json.Unmarshal(b, &v); e != nil {
		return nil, fmt.Errorf("invalid connector config: %w", e)
	}
	sort.Slice(v, func(i, j int) bool { return v[i].Name < v[j].Name })
	return v, nil
}
func Save(home string, v []Config) error {
	if e := os.MkdirAll(home, 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(file(home), append(b, '\n'), 0600)
}
func Upsert(home string, c Config) error {
	if c.Name == "" || c.Provider == "" || c.Model == "" || c.SecretRef == "" {
		return fmt.Errorf("name, provider, model, and secretRef are required")
	}
	switch c.Provider {
	case "openai", "anthropic", "azure-openai", "gcp-vertex", "aws-bedrock", "custom":
	default:
		return fmt.Errorf("unsupported provider %q", c.Provider)
	}
	v, e := List(home)
	if e != nil {
		return e
	}
	for i := range v {
		if v[i].Name == c.Name {
			v[i] = c
			return Save(home, v)
		}
	}
	return Save(home, append(v, c))
}
func Remove(home, name string) error {
	v, e := List(home)
	if e != nil {
		return e
	}
	out := v[:0]
	found := false
	for _, c := range v {
		if c.Name == name {
			found = true
		} else {
			out = append(out, c)
		}
	}
	if !found {
		return fmt.Errorf("connector %q is not configured", name)
	}
	return Save(home, out)
}
