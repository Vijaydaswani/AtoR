// Package policy stores the installation-wide developer safety policy.
package policy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"ator/internal/spec"
)

type Policy struct {
	DeveloperMode    bool `json:"developerMode"`
	AllowCommandExec bool `json:"allowCommandExec"`
	AllowNetwork     bool `json:"allowNetwork"`
}

func Path(home string) string { return filepath.Join(home, "policy.json") }

func Load(home string) (Policy, error) {
	p := Policy{}
	b, err := os.ReadFile(Path(home))
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("invalid AToR policy: %w", err)
	}
	return p, nil
}

func Save(home string, p Policy) error {
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(Path(home), append(b, '\n'), 0600)
}

func (p Policy) Check(agent *spec.Package, grants []string) error {
	if agent.Manifest.Spec.Mode == "developer" && !p.DeveloperMode {
		return fmt.Errorf("developer mode is disabled by the global policy; run ator policy enable-developer")
	}
	for _, g := range grants {
		if g == "exec_command" {
			if agent.Manifest.Spec.Mode != "developer" {
				return fmt.Errorf("exec_command requires agent mode: developer")
			}
			if !p.AllowCommandExec {
				return fmt.Errorf("command execution is disabled by the global policy; run ator policy allow-exec")
			}
		}
	}
	if agent.Manifest.Spec.Permissions.Network == "allow" && !p.AllowNetwork {
		return fmt.Errorf("network access is disabled by the global policy; run ator policy allow-network")
	}
	return nil
}
