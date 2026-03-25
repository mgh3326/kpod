package cmd

import (
	"fmt"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show Pod status",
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
		status, err := k.GetPodStatus(cfg.PodName())
		if err != nil {
			return err
		}

		fmt.Printf("%s: %s\n", cfg.PodName(), status)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
