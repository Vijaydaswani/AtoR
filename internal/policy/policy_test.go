package policy_test

import (
	"testing"

	"ator/internal/policy"
	"ator/internal/spec"
)

func TestDeveloperPolicyRequiresExplicitEnables(t *testing.T) {
	p := policy.Policy{}
	dev := &spec.Package{Manifest: spec.Manifest{Spec: spec.AgentSpec{Mode: "developer", Permissions: spec.Permissions{Network: "allow"}}}}
	if err := p.Check(dev, []string{"exec_command"}); err == nil {
		t.Fatal("disabled policy accepted developer execution")
	}
	p.DeveloperMode, p.AllowCommandExec, p.AllowNetwork = true, true, true
	if err := p.Check(dev, []string{"exec_command"}); err != nil {
		t.Fatalf("enabled policy rejected developer execution: %v", err)
	}
}
