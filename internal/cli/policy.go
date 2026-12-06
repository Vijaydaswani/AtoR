package cli

import (
	"fmt"

	"ator/internal/policy"
	"github.com/spf13/cobra"
)

func policyCommand(home *string) *cobra.Command {
	root := &cobra.Command{Use: "policy", Short: "Manage the global AToR developer policy"}
	load := func() (policy.Policy, error) { return policy.Load(*home) }
	set := func(c *cobra.Command, change func(*policy.Policy)) error {
		p, err := load()
		if err != nil {
			return err
		}
		change(&p)
		if err = policy.Save(*home, p); err != nil {
			return err
		}
		return output(c, p)
	}
	root.AddCommand(&cobra.Command{Use: "status", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		p, err := load()
		if err != nil {
			return err
		}
		return output(c, p)
	}})
	root.AddCommand(&cobra.Command{Use: "enable-developer", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.DeveloperMode = true })
	}})
	root.AddCommand(&cobra.Command{Use: "disable-developer", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.DeveloperMode = false })
	}})
	root.AddCommand(&cobra.Command{Use: "allow-exec", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.AllowCommandExec = true })
	}})
	root.AddCommand(&cobra.Command{Use: "deny-exec", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.AllowCommandExec = false })
	}})
	root.AddCommand(&cobra.Command{Use: "allow-network", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.AllowNetwork = true })
	}})
	root.AddCommand(&cobra.Command{Use: "deny-network", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		return set(c, func(p *policy.Policy) { p.AllowNetwork = false })
	}})
	root.AddCommand(&cobra.Command{Use: "help", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		_, _ = fmt.Fprintln(c.OutOrStdout(), "Use ator policy status to inspect the global developer policy.")
		return nil
	}})
	return root
}
