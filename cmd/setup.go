package cmd

import (
	"fmt"
	"strings"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup <app>",
	Short: "Clone and setup an app on the Pod",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		appName := args[0]

		configDir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		cfg, err := config.Load(configDir)
		if err != nil {
			return err
		}

		app, ok := cfg.Apps[appName]
		if !ok {
			return fmt.Errorf("app '%s' not found in ~/.kpod/apps/", appName)
		}

		remoteDir := app.RemoteDir
		if remoteDir == "" {
			remoteDir = "/root/" + app.Name
		}

		// Safety guard: ensure remoteDir is absolute and under /root/
		if !strings.HasPrefix(remoteDir, "/root/") {
			return fmt.Errorf("remote_dir must be under /root/, got '%s'", remoteDir)
		}
		if remoteDir == "/root/" || remoteDir == "/root" {
			return fmt.Errorf("remote_dir cannot be /root/ itself")
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}
		podName := cfg.PodName()

		// Clone repo
		fmt.Printf("Cloning %s...\n", app.Repo)
		cloneCmd := fmt.Sprintf("rm -rf %s && git clone %s %s", remoteDir, app.Repo, remoteDir)
		if err := k.Exec(podName, "main", false, "bash", "-c", cloneCmd); err != nil {
			return fmt.Errorf("clone failed: %w", err)
		}

		// Init submodules
		if app.Submodules {
			fmt.Println("Initializing submodules...")
			subCmd := fmt.Sprintf("cd %s && git submodule init && git submodule update", remoteDir)
			if err := k.Exec(podName, "main", false, "bash", "-c", subCmd); err != nil {
				return fmt.Errorf("submodule init failed: %w", err)
			}
		}

		// Run post_setup commands
		for i, setupCmd := range app.PostSetup {
			fmt.Printf("[%d/%d] %s\n", i+1, len(app.PostSetup), setupCmd)
			fullCmd := fmt.Sprintf("cd %s && %s", remoteDir, setupCmd)
			if err := k.Exec(podName, "main", false, "bash", "-c", fullCmd); err != nil {
				return fmt.Errorf("post_setup command failed: %w", err)
			}
		}

		fmt.Printf("Setup %s complete.\n", appName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}
