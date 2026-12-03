package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Server struct {
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Transport    string   `json:"transport"`
	AuthEnv      string   `json:"authEnv,omitempty"`
	SecretRef    string   `json:"secretRef,omitempty"`
	AllowedTools []string `json:"allowedTools"`
}

func path(home string) string { return filepath.Join(home, "mcp.json") }

func List(home string) ([]Server, error) {
	b, err := os.ReadFile(path(home))
	if os.IsNotExist(err) {
		return []Server{}, nil
	}
	if err != nil {
		return nil, err
	}
	var v []Server
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("invalid MCP config: %w", err)
	}
	sort.Slice(v, func(i, j int) bool { return v[i].Name < v[j].Name })
	return v, nil
}

func Save(home string, servers []Server) error {
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(home), append(b, '\n'), 0600)
}

func Add(home string, server Server) error {
	if server.Name == "" || server.URL == "" {
		return fmt.Errorf("MCP server name and URL are required")
	}
	if server.Transport == "" {
		server.Transport = "streamable-http"
	}
	v, err := List(home)
	if err != nil {
		return err
	}
	for i := range v {
		if v[i].Name == server.Name {
			v[i] = server
			return Save(home, v)
		}
	}
	return Save(home, append(v, server))
}

func Remove(home, name string) error {
	v, err := List(home)
	if err != nil {
		return err
	}
	out := v[:0]
	found := false
	for _, s := range v {
		if s.Name == name {
			found = true
			continue
		}
		out = append(out, s)
	}
	if !found {
		return fmt.Errorf("MCP server %q is not configured", name)
	}
	return Save(home, out)
}
