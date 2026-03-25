package cmd

import (
	"fmt"
	"strings"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var tunnelCmd = &cobra.Command{
	Use:   "tunnel [local:]remote",
	Short: "Port-forward to Pod",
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

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		var ports string
		if len(args) > 0 {
			ports = args[0]
			// If just a number, use same port for local and remote
			if !strings.Contains(ports, ":") {
				ports = ports + ":" + ports
			}
		} else {
			// Use first port from first app config
			for _, app := range cfg.Apps {
				if len(app.Ports) > 0 {
					ports = fmt.Sprintf("%d:%d", app.Ports[0], app.Ports[0])
					break
				}
			}
			if ports == "" {
				return fmt.Errorf("no port specified and no default port in app config")
			}
		}

		fmt.Printf("Forwarding %s → %s\n", ports, cfg.PodName())
		return k.PortForward(cfg.PodName(), ports)
	},
}

func init() {
	rootCmd.AddCommand(tunnelCmd)
}
