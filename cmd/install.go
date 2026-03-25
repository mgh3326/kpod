package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Bootstrap Pod environment (packages, dotfiles)",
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
		podName := cfg.PodName()

		// Run install commands
		for i, installCmd := range cfg.Install {
			fmt.Printf("[%d/%d] %s\n", i+1, len(cfg.Install), installCmd)
			if err := k.Exec(podName, "main", false, "bash", "-c", installCmd); err != nil {
				return fmt.Errorf("install command failed: %w", err)
			}
		}

		// Upload dotfiles
		if len(cfg.Dotfiles) > 0 {
			fmt.Println("Uploading dotfiles...")
			dotfilesDir := filepath.Join(configDir, "dotfiles")
			for _, df := range cfg.Dotfiles {
				src := filepath.Join(dotfilesDir, df.Src)
				dest := podName + ":" + df.Dest
				fmt.Printf("  %s → %s\n", df.Src, df.Dest)
				if err := k.Cp(src, dest); err != nil {
					return fmt.Errorf("uploading dotfile %s: %w", df.Src, err)
				}
			}
		}

		fmt.Println("Install complete.")
		return nil
	},
}
func init() {
	rootCmd.AddCommand(installCmd)
}
