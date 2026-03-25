package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/mgh3326/kpod/pkg/sync"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync [app]",
	Short: "Sync local code to Pod via tar-pipe",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		configDir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		cfg, err := config.Load(configDir)
		if err != nil {
			return err
		}

		// Determine which app to sync
		var app *config.App
		if len(args) > 0 {
			var ok bool
			app, ok = cfg.Apps[args[0]]
			if !ok {
				return fmt.Errorf("app '%s' not found in ~/.kpod/apps/", args[0])
			}
		} else {
			// Auto-detect from current directory name
			cwd, _ := os.Getwd()
			dirName := filepath.Base(cwd)
			if a, ok := cfg.Apps[dirName]; ok {
				app = a
			} else if len(cfg.Apps) == 1 {
				for _, a := range cfg.Apps {
					app = a
				}
			} else {
				return fmt.Errorf("could not detect app from directory '%s', specify one: kpod sync <app>", dirName)
			}
		}

		localDir := app.LocalDir
		if localDir == "" {
			return fmt.Errorf("local_dir not set for app '%s'", app.Name)
		}
		localDir, _ = filepath.Abs(localDir)

		remoteDir := app.RemoteDir
		if remoteDir == "" {
			remoteDir = "/root/" + app.Name
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}
		return sync.TarPipe(k, cfg.PodName(), localDir, remoteDir)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
