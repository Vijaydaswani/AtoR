package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"ator/internal/console"
	"ator/internal/control"
	workspacecatalog "ator/internal/workspace"
	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
)

func uiCommand(home *string) *cobra.Command {
	var listen string
	c := &cobra.Command{Use: "serve", Aliases: []string{"ui"}, Short: "Serve the local agent runtime and interactive console", Args: exact(0), RunE: func(c *cobra.Command, a []string) error {
		h, _, err := net.SplitHostPort(listen)
		ip := net.ParseIP(h)
		if err != nil || ip == nil || !ip.IsLoopback() {
			return invalid(fmt.Errorf("console must bind a numeric loopback address"))
		}
		workspace, err := os.Getwd()
		if err != nil {
			return err
		}
		// When --home points at a project runtime, use that project's root
		// even if the command was launched from another directory.
		if _, statErr := os.Stat(filepath.Join(workspace, "ator.workspace.yaml")); os.IsNotExist(statErr) {
			candidate := filepath.Dir(*home)
			if _, markerErr := os.Stat(filepath.Join(candidate, "ator.workspace.yaml")); markerErr == nil || func() error { _, e := os.Stat(filepath.Join(candidate, ".ator", "ator.workspace.yaml")); return e }() == nil {
				workspace = candidate
			}
		}
		activeHome := *home
		// There is one user-level console. The selected project keeps its state
		// in activeHome, while the service lock and control metadata always live
		// under ~/.ator/service so every workspace client reaches this process.
		serviceHome := rootServiceHome()
		if err = os.MkdirAll(serviceHome, 0700); err != nil {
			return err
		}
		// Mark a newly discovered directory as an AToR workspace. The marker
		// lets later commands find the same runtime from nested directories.
		marker := filepath.Join(*home, "ator.workspace.yaml")
		if _, statErr := os.Stat(marker); os.IsNotExist(statErr) {
			if err = os.WriteFile(marker, []byte("apiVersion: ator.dev/v1alpha1\nkind: Workspace\nmetadata:\n  name: "+filepath.Base(filepath.Dir(*home))+"\n"), 0644); err != nil {
				return err
			}
		}
		if err = workspacecatalog.Register(filepath.Base(workspace), workspace); err != nil {
			return err
		}
		lock := flock.New(filepath.Join(serviceHome, "runtime.lock"))
		locked, err := lock.TryLock()
		if err != nil {
			return err
		}
		if !locked {
			return fmt.Errorf("a runtime is already using this home")
		}
		defer lock.Unlock()
		app, err := console.New(c.Context(), activeHome, workspace, Version)
		if err != nil {
			return err
		}
		defer app.Close()
		app.AutoInstallBackend()
		ln, err := net.Listen("tcp", listen)
		if err != nil {
			return err
		}
		defer ln.Close()
		if err = control.Publish(serviceHome, ln.Addr().String(), app.SessionToken()); err != nil {
			return err
		}
		defer os.Remove(filepath.Join(serviceHome, "runtime.json"))
		srv := &http.Server{Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
		finished := make(chan struct{})
		defer close(finished)
		go func() {
			select {
			case <-c.Context().Done():
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = srv.Shutdown(ctx)
			case <-finished:
			}
		}()
		printBanner(c.OutOrStdout())
		fmt.Fprintln(c.OutOrStdout(), "AToR console: http://"+ln.Addr().String())
		if err = srv.Serve(ln); errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}}
	c.Flags().StringVar(&listen, "listen", "127.0.0.1:8787", "Loopback address for the console")
	return c
}
