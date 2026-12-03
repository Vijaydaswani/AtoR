package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

const rootServiceLabel = "dev.ator.runtime"

func rootServiceCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "service", Short: "Manage the background root AToR service"}
	cmd.AddCommand(rootServiceAction("install"), rootServiceAction("restart"), rootServiceAction("status"), rootServiceAction("uninstall"))
	return cmd
}

func rootServiceAction(action string) *cobra.Command {
	return &cobra.Command{Use: action, Short: strings.Title(action) + " the background root AToR service", Args: exact(0), RunE: func(c *cobra.Command, _ []string) error {
		if os.Getenv("HOME") == "" {
			return invalid(fmt.Errorf("home directory is unavailable"))
		}
		if _, err := exec.LookPath("launchctl"); err != nil {
			return invalid(fmt.Errorf("background service installation currently requires macOS launchd"))
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		plistDir := filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents")
		plist := filepath.Join(plistDir, rootServiceLabel+".plist")
		uid := strconv.Itoa(os.Getuid())
		domain := "gui/" + uid
		bootout := func() { _ = exec.Command("launchctl", "bootout", domain+"/"+rootServiceLabel).Run() }
		if action == "status" {
			out, err := exec.Command("launchctl", "print", domain+"/"+rootServiceLabel).CombinedOutput()
			if err != nil {
				return invalid(fmt.Errorf("AToR root service is not running"))
			}
			fmt.Fprint(c.OutOrStdout(), string(out))
			return nil
		}
		if action == "uninstall" {
			bootout()
			_ = os.Remove(plist)
			fmt.Fprintln(c.OutOrStdout(), "AToR root service uninstalled")
			return nil
		}
		if err = os.MkdirAll(plistDir, 0700); err != nil {
			return err
		}
		serviceHome := filepath.Join(os.Getenv("HOME"), ".ator")
		if err = os.MkdirAll(serviceHome, 0700); err != nil {
			return err
		}
		content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array><string>%s</string><string>serve</string><string>--home</string><string>%s</string><string>--listen</string><string>127.0.0.1:8787</string></array>
<key>RunAtLoad</key><true/><key>KeepAlive</key><true/>
<key>StandardOutPath</key><string>%s</string><key>StandardErrorPath</key><string>%s</string>
</dict></plist>
`, rootServiceLabel, exe, serviceHome, filepath.Join(os.TempDir(), "ator-service.log"), filepath.Join(os.TempDir(), "ator-service-error.log"))
		if err = os.WriteFile(plist, []byte(content), 0600); err != nil {
			return err
		}
		bootout()
		if err = exec.Command("launchctl", "bootstrap", domain, plist).Run(); err != nil {
			return err
		}
		fmt.Fprintln(c.OutOrStdout(), "AToR root service running in the background")
		return nil
	}}
}
