package cmd

import (
	"fmt"
	"time"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete development Pod",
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

		fmt.Println("Deleting pod", cfg.PodName())
		if err := k.Run("delete", "pod", cfg.PodName()); err != nil {
			return err
		}

		fmt.Println("Waiting for pod to be gone...")
		return k.WaitForGone(cfg.PodName(), 60*time.Second)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
