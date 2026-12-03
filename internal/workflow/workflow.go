package workflow

import (
	"bytes"
	"fmt"
	"go.yaml.in/yaml/v3"
	"io"
	"os"
	"sort"
	"strings"
)

// Manifest is the portable workflow document shared by the CLI and console.
// Stages form a dependency graph; stages with the same parallel group may run together.
type Manifest struct {
	APIVersion string   `yaml:"apiVersion,omitempty" json:"apiVersion,omitempty"`
	Kind       string   `yaml:"kind,omitempty" json:"kind,omitempty"`
	Metadata   Metadata `yaml:"metadata,omitempty" json:"metadata,omitempty"`
	Spec       Spec     `yaml:"spec,omitempty" json:"spec,omitempty"`
	Pipeline   []Stage  `yaml:"pipeline,omitempty" json:"pipeline,omitempty"` // legacy shorthand
}
type Metadata struct {
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
}
type Spec struct {
	Stages []Stage `yaml:"stages,omitempty" json:"stages,omitempty"`
}
type Stage struct {
	ID              string   `yaml:"id,omitempty" json:"id,omitempty"`
	Agent           string   `yaml:"agent" json:"agent"`
	Task            string   `yaml:"task" json:"task"`
	Needs           []string `yaml:"needs,omitempty" json:"needs,omitempty"`
	Retry           int      `yaml:"retry,omitempty" json:"retry,omitempty"`
	Condition       string   `yaml:"condition,omitempty" json:"condition,omitempty"`
	ParallelGroup   string   `yaml:"parallelGroup,omitempty" json:"parallelGroup,omitempty"`
	ContinueOnError bool     `yaml:"continueOnError,omitempty" json:"continueOnError,omitempty"`
}

func (m *Manifest) Stages() []Stage {
	if len(m.Spec.Stages) > 0 {
		return m.Spec.Stages
	}
	return m.Pipeline
}
func (m *Manifest) Normalize() {
	s := m.Stages()
	for i := range s {
		if s[i].ID == "" {
			s[i].ID = fmt.Sprintf("stage-%d", i+1)
		}
	}
	m.Spec.Stages = s
	m.Pipeline = nil
	if m.APIVersion == "" {
		m.APIVersion = "ator.dev/v1alpha1"
	}
	if m.Kind == "" {
		m.Kind = "Workflow"
	}
}
func (m Manifest) Validate() error {
	stages := m.Stages()
	if len(stages) == 0 {
		return fmt.Errorf("workflow requires at least one stage")
	}
	seen := map[string]bool{}
	for i, s := range stages {
		if strings.TrimSpace(s.Agent) == "" || strings.TrimSpace(s.Task) == "" {
			return fmt.Errorf("stage %d requires agent and task", i+1)
		}
		if s.ID == "" {
			return fmt.Errorf("stage %d requires id", i+1)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate stage id %q", s.ID)
		}
		seen[s.ID] = true
		if s.Retry < 0 || s.Retry > 10 {
			return fmt.Errorf("stage %s retry must be between 0 and 10", s.ID)
		}
	}
	for _, s := range stages {
		for _, n := range s.Needs {
			if !seen[n] {
				return fmt.Errorf("stage %s depends on unknown stage %q", s.ID, n)
			}
			if n == s.ID {
				return fmt.Errorf("stage %s cannot depend on itself", s.ID)
			}
		}
	}
	return nil
}
func Parse(data []byte) (Manifest, error) {
	if len(data) > 64<<10 {
		return Manifest{}, fmt.Errorf("workflow manifest exceeds 64 KiB")
	}
	var m Manifest
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return m, fmt.Errorf("expected one YAML document")
	}
	m.Normalize()
	if err := m.Validate(); err != nil {
		return m, err
	}
	return m, nil
}
func Load(path string) (Manifest, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return Manifest{}, e
	}
	return Parse(b)
}
func Encode(m Manifest) ([]byte, error) {
	m.Normalize()
	if e := m.Validate(); e != nil {
		return nil, e
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if e := enc.Encode(m); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func SortStages(stages []Stage) []Stage {
	out := append([]Stage(nil), stages...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
