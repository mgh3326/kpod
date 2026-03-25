package cmd

import (
	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var consoleCmd = &cobra.Command{
	Use:   "console [-- command...]",
	Short: "Open interactive shell or run a command on Pod",
	// Accept arbitrary args after --
	DisableFlagParsing: false,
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

		if len(args) > 0 {
			// Non-interactive: kpod console -- <command>
			return k.Exec(cfg.PodName(), "main", false, args...)
		}

		// Interactive: kpod console
		return k.Exec(cfg.PodName(), "main", true, "bash")
	},
}

func init() {
	rootCmd.AddCommand(consoleCmd)
}
