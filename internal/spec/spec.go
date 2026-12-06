package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"

	"ator"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const Version = "ator.dev/v1alpha1"
const MaxFileBytes = 4 << 20
const MaxBundleBytes = 32 << 20

type Manifest struct {
	APIVersion string    `yaml:"apiVersion" json:"apiVersion"`
	Kind       string    `yaml:"kind" json:"kind"`
	Metadata   Metadata  `yaml:"metadata" json:"metadata"`
	Spec       AgentSpec `yaml:"spec" json:"spec"`
}
type Metadata struct {
	Name    string `yaml:"name" json:"name"`
	Version string `yaml:"version" json:"version"`
}
type AgentSpec struct {
	Mode         string      `yaml:"mode" json:"mode"`
	Instructions string      `yaml:"instructions" json:"instructions"`
	Intent       Intent      `yaml:"intent,omitempty" json:"intent,omitempty"`
	Model        Model       `yaml:"model" json:"model"`
	Tools        []Tool      `yaml:"tools" json:"tools"`
	Permissions  Permissions `yaml:"permissions" json:"permissions"`
	Limits       Limits      `yaml:"limits" json:"limits"`
	OutputSchema string      `yaml:"outputSchema" json:"outputSchema"`
}
type Intent struct {
	Role       string   `yaml:"role,omitempty" json:"role,omitempty"`
	Purpose    string   `yaml:"purpose,omitempty" json:"purpose,omitempty"`
	Inputs     []string `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	Outputs    []string `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	Completion string   `yaml:"completion,omitempty" json:"completion,omitempty"`
}
type Model struct {
	Capabilities []string `yaml:"capabilities" json:"capabilities"`
}
type Tool struct {
	Name   string `yaml:"name" json:"name"`
	Source string `yaml:"source" json:"source"`
}
type Mount struct {
	Path   string `yaml:"path" json:"path"`
	Access string `yaml:"access" json:"access"`
}
type Permissions struct {
	Mounts  []Mount `yaml:"mounts" json:"mounts"`
	Network string  `yaml:"network" json:"network"`
}
type Limits struct {
	TimeoutSeconds int `yaml:"timeoutSeconds" json:"timeoutSeconds"`
	MaxTurns       int `yaml:"maxTurns" json:"maxTurns"`
	MaxToolCalls   int `yaml:"maxToolCalls" json:"maxToolCalls"`
	MaxTokens      int `yaml:"maxTokens" json:"maxTokens"`
}
type Package struct {
	Manifest Manifest
	Files    map[string][]byte
	Output   *jsonschema.Schema
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

var manifestSchema = sync.OnceValues(func() (*jsonschema.Schema, error) {
	var document any
	if err := json.Unmarshal(ator.ManifestSchema, &document); err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.UseLoader(denyLoader{})
	if err := c.AddResource("urn:ator:manifest", document); err != nil {
		return nil, err
	}
	return c.Compile("urn:ator:manifest")
})

func SafePath(p string) bool {
	return p != "." && fs.ValidPath(p) && !strings.ContainsAny(p, "\\:\x00")
}
func Forbidden(p string) bool {
	for _, part := range strings.Split(strings.ToLower(p), "/") {
		if part == ".git" || part == ".ator" || part == ".tools" || part == "node_modules" || part == ".env" || strings.HasPrefix(part, ".env.") || part == "credentials.json" || part == "id_rsa" || part == "id_ed25519" || strings.HasSuffix(part, ".pem") || strings.HasSuffix(part, ".key") {
			return true
		}
	}
	return false
}

func Load(dir string) (*Package, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files := map[string][]byte{}
	var total int64
	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p == "." {
			return nil
		}
		if Forbidden(p) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !SafePath(p) {
			return fmt.Errorf("unsafe package path %q", p)
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("package contains non-regular file %q", p)
		}
		f, e := root.Open(p)
		if e != nil {
			return e
		}
		defer f.Close()
		st, e := f.Stat()
		if e != nil {
			return e
		}
		if !st.Mode().IsRegular() {
			return fmt.Errorf("not a regular file: %s", p)
		}
		b, e := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
		if e != nil {
			return e
		}
		if len(b) > MaxFileBytes {
			return fmt.Errorf("file exceeds 4 MiB: %s", p)
		}
		total += int64(len(b))
		if total > MaxBundleBytes || len(files) >= 2048 {
			return fmt.Errorf("package limit exceeded")
		}
		files[p] = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	return Parse(files)
}

func Parse(files map[string][]byte) (*Package, error) {
	b, ok := files["Agentfile.yaml"]
	if !ok {
		return nil, fmt.Errorf("Agentfile.yaml is required")
	}
	var m Manifest
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(&m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("exactly one YAML document is required")
	}
	ms, err := manifestSchema()
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var value any
	if err = json.Unmarshal(encoded, &value); err != nil {
		return nil, err
	}
	if err = ms.Validate(value); err != nil {
		return nil, fmt.Errorf("manifest schema: %w", err)
	}
	if m.APIVersion != Version || m.Kind != "Agent" || (m.Spec.Mode != "declarative" && m.Spec.Mode != "developer") {
		return nil, fmt.Errorf("expected %s, kind Agent, mode declarative or developer", Version)
	}
	if !namePattern.MatchString(m.Metadata.Name) || !versionPattern.MatchString(m.Metadata.Version) {
		return nil, fmt.Errorf("invalid name or semantic version")
	}
	if parts := strings.SplitN(strings.SplitN(m.Metadata.Version, "+", 2)[0], "-", 2); len(parts) == 2 {
		for _, v := range strings.Split(parts[1], ".") {
			if len(v) > 1 && v[0] == '0' && strings.Trim(v, "0123456789") == "" {
				return nil, fmt.Errorf("numeric prerelease identifier has a leading zero")
			}
		}
	}
	for _, p := range []string{m.Spec.Instructions, m.Spec.OutputSchema} {
		if !SafePath(p) {
			return nil, fmt.Errorf("invalid internal path %q", p)
		}
		if len(files[p]) == 0 {
			return nil, fmt.Errorf("missing or empty package file %q", p)
		}
	}
	if m.Spec.Permissions.Network != "deny" && m.Spec.Permissions.Network != "allow" {
		return nil, fmt.Errorf("permissions.network must be deny or allow")
	}
	seen := map[string]bool{}
	for _, t := range m.Spec.Tools {
		if seen[t.Name] || !namePattern.MatchString(strings.ReplaceAll(t.Name, "_", "-")) {
			return nil, fmt.Errorf("invalid or duplicate tool %q", t.Name)
		}
		seen[t.Name] = true
		if (t.Name != "read_file" || t.Source != "builtin:read-file") && (t.Name != "list_files" || t.Source != "builtin:list-files") && (t.Name != "search_repositories" || t.Source != "mcp:github/search-repositories") && (t.Name != "write_file" || t.Source != "builtin:write-file") && (t.Name != "exec_command" || t.Source != "builtin:exec-command") {
			return nil, fmt.Errorf("unsupported tool %q", t.Name)
		}
	}
	for _, c := range m.Spec.Model.Capabilities {
		if c != "tool-calling" && c != "json-output" {
			return nil, fmt.Errorf("unsupported model capability %q", c)
		}
	}
	seen = map[string]bool{}
	for _, mount := range m.Spec.Permissions.Mounts {
		if mount.Access != "ro" && mount.Access != "rw" || mount.Path == "/" || !strings.HasPrefix(mount.Path, "/") || !SafePath(strings.TrimPrefix(mount.Path, "/")) || path.Clean(mount.Path) != mount.Path || seen[mount.Path] {
			return nil, fmt.Errorf("invalid mount %q", mount.Path)
		}
		seen[mount.Path] = true
	}
	l := m.Spec.Limits
	if l.TimeoutSeconds < 1 || l.TimeoutSeconds > 3600 || l.MaxTurns < 1 || l.MaxTurns > 100 || l.MaxToolCalls < 1 || l.MaxToolCalls > 1000 || l.MaxTokens < 1 || l.MaxTokens > 1000000 {
		return nil, fmt.Errorf("limits must be positive and within supported bounds")
	}
	var schema any
	if err := json.Unmarshal(files[m.Spec.OutputSchema], &schema); err != nil {
		return nil, fmt.Errorf("output schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	c.UseLoader(denyLoader{})
	if err := c.AddResource("urn:ator:output", schema); err != nil {
		return nil, err
	}
	s, err := c.Compile("urn:ator:output")
	if err != nil {
		return nil, fmt.Errorf("output schema: %w", err)
	}
	return &Package{Manifest: m, Files: files, Output: s}, nil
}

type denyLoader struct{}

func (denyLoader) Load(url string) (any, error) {
	return nil, fmt.Errorf("external schema reference is disabled: %s", url)
}
