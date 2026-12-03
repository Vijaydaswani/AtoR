package cli

import (
	"os"

	"ator/internal/secrets"
	"github.com/spf13/cobra"
)

func vaultPassword(flag string) string {
	if flag != "" {
		return flag
	}
	return os.Getenv("ATOR_VAULT_PASSWORD")
}

func refreshRootVault(c *cobra.Command, password string) {
	if client, err := connectRuntime(); err == nil {
		var ignored map[string]any
		_ = client.Do(c.Context(), "POST", "/api/secrets/unlock", map[string]string{"password": password}, &ignored)
	}
}

func secretsCommand(home *string) *cobra.Command {
	var password string
	root := &cobra.Command{Use: "secret", Aliases: []string{"secrets"}, Short: "Manage encrypted workspace secrets"}
	unlock := &cobra.Command{Use: "unlock", Short: "Unlock the vault in the background root service", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		pw := vaultPassword(password)
		client, err := connectRuntime()
		if err == nil {
			var result map[string]any
			if err = client.Do(c.Context(), "POST", "/api/secrets/unlock", map[string]string{"password": pw}, &result); err == nil {
				return output(c, result)
			}
		}
		v := secrets.New(*home)
		if err := v.Unlock(pw); err != nil {
			return invalid(err)
		}
		return output(c, map[string]any{"unlocked": true, "count": len(v.Names()), "service": false})
	}}
	lock := &cobra.Command{Use: "lock", Short: "Lock the vault in the background root service", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		client, err := connectRuntime()
		if err != nil {
			return err
		}
		var result map[string]any
		if err = client.Do(c.Context(), "POST", "/api/secrets/lock", map[string]any{}, &result); err != nil {
			return err
		}
		return output(c, result)
	}}
	list := &cobra.Command{Use: "list", Short: "List secret names without revealing values", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		v := secrets.New(*home)
		if err := v.Unlock(vaultPassword(password)); err != nil {
			return invalid(err)
		}
		return output(c, v.Names())
	}}
	set := &cobra.Command{Use: "set <name> <value>", Short: "Store or replace an encrypted secret", Args: exact(2), RunE: func(c *cobra.Command, a []string) error {
		v := secrets.New(*home)
		if err := v.Unlock(vaultPassword(password)); err != nil {
			return invalid(err)
		}
		if err := v.Set(a[0], a[1]); err != nil {
			return invalid(err)
		}
		refreshRootVault(c, vaultPassword(password))
		return output(c, map[string]any{"name": a[0], "stored": true})
	}}
	remove := &cobra.Command{Use: "delete <name>", Aliases: []string{"remove"}, Short: "Delete an encrypted secret", Args: exact(1), RunE: func(c *cobra.Command, a []string) error {
		v := secrets.New(*home)
		if err := v.Unlock(vaultPassword(password)); err != nil {
			return invalid(err)
		}
		if err := v.Delete(a[0]); err != nil {
			return invalid(err)
		}
		refreshRootVault(c, vaultPassword(password))
		return output(c, map[string]any{"name": a[0], "deleted": true})
	}}
	for _, cmd := range []*cobra.Command{unlock, lock, list, set, remove} {
		cmd.Flags().StringVar(&password, "password", "", "Vault password (or ATOR_VAULT_PASSWORD)")
		root.AddCommand(cmd)
	}
	return root
}
