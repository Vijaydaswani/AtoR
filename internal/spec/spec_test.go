package spec_test

import (
	"ator/internal/spec"
	"ator/internal/testutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRejectInvalidManifests(t *testing.T) {
	for _, tc := range []struct{ name, old, new string }{
		{"unknown permission", "network: deny", "network: deny\n    privileged: true"},
		{"traversal", "prompts/system.md", "../outside.md"},
		{"network", "network: deny", "network: maybe"},
		{"unsupported code", "mode: declarative", "mode: custom"},
		{"zero budget", "maxTurns: 12", "maxTurns: 0"},
		{"duplicate tool", "name: read_file", "name: list_files"},
		{"leading version zero", "version: 0.1.0", "version: 01.1.0"},
		{"numeric prerelease zero", "version: 0.1.0", "version: 1.0.0-01"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := testutil.Files(t)
			f["Agentfile.yaml"] = []byte(strings.Replace(string(f["Agentfile.yaml"]), tc.old, tc.new, 1))
			if _, err := spec.Parse(f); err == nil {
				t.Fatal("unsafe manifest accepted")
			}
		})
	}
}
func TestExternalSchemaBlocked(t *testing.T) {
	f := testutil.Files(t)
	f["schemas/result.json"] = []byte(`{"$ref":"https://example.invalid/remote.json"}`)
	if _, err := spec.Parse(f); err == nil {
		t.Fatal("external reference accepted")
	}
}
func TestSymlinkAndSecretHandling(t *testing.T) {
	dir := t.TempDir()
	for n, b := range testutil.Files(t) {
		p := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("SECRET=hidden"), 0600); err != nil {
		t.Fatal(err)
	}
	p, err := spec.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Files[".env"]; ok {
		t.Fatal("secret packaged")
	}
	if err := os.Symlink(filepath.Join(dir, "Agentfile.yaml"), filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := spec.Load(dir); err == nil {
		t.Fatal("symlink packaged")
	}
}
