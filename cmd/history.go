package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Manage bash history (backup/restore)",
}

var historyBackupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup Pod bash_history to local",
	RunE: func(cmd *cobra.Command, args []string) error {
		configDir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		cfg, err := config.Load(configDir)
		if err != nil {
			return err
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		dest := filepath.Join(configDir, "bash_history")
		src := cfg.PodName() + ":/root/.bash_history"

		fmt.Println("Backing up bash_history...")
		return k.Cp(src, dest)
	},
}

var historyRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore bash_history to Pod",
	RunE: func(cmd *cobra.Command, args []string) error {
		configDir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		cfg, err := config.Load(configDir)
		if err != nil {
			return err
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		src := filepath.Join(configDir, "bash_history")
		dest := cfg.PodName() + ":/root/.bash_history"

		fmt.Println("Restoring bash_history...")
		return k.Cp(src, dest)
	},
}
func init() {
	historyCmd.AddCommand(historyBackupCmd)
	historyCmd.AddCommand(historyRestoreCmd)
	rootCmd.AddCommand(historyCmd)
}
