package cmd

import (
	"fmt"
	"strings"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var cpCmd = &cobra.Command{
	Use:   "cp <src> <dest>",
	Short: "Copy files to/from Pod (prefix 'pod:' for remote paths)",
	Args:  cobra.ExactArgs(2),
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

		src := args[0]
		dest := args[1]

		// Replace "pod:" prefix with actual pod name
		if strings.HasPrefix(src, "pod:") {
			src = podName + ":" + strings.TrimPrefix(src, "pod:")
		}
		if strings.HasPrefix(dest, "pod:") {
			dest = podName + ":" + strings.TrimPrefix(dest, "pod:")
		}

		fmt.Printf("Copying %s → %s\n", src, dest)
		return k.Cp(src, dest)
	},
}

func init() {
	rootCmd.AddCommand(cpCmd)
}
