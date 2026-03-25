package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize kpod configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		reader := bufio.NewReader(os.Stdin)

		prompt := func(label, defaultVal string) string {
			if defaultVal != "" {
				fmt.Printf("%s [%s]: ", label, defaultVal)
			} else {
				fmt.Printf("%s: ", label)
			}
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			if input == "" {
				return defaultVal
			}
			return input
		}

		cfg := &config.Config{}
		cfg.Context = prompt("Kubernetes context", "")
		cfg.Namespace = prompt("Namespace", "")
		cfg.User = prompt("Username", "")
		cfg.Image = prompt("Container image", "")
		cfg.ImagePullPolicy = prompt("Image pull policy", "Always")
		cfg.Secret = prompt("K8s Secret name", "")
		cfg.ServiceAccount = prompt("Service account", "")
		cfg.Resources.CPU = prompt("CPU request", "200m")
		cfg.Resources.Memory = prompt("Memory request", "500Mi")

		// Create directories
		os.MkdirAll(dir, 0755)
		os.MkdirAll(filepath.Join(dir, "apps"), 0755)
		os.MkdirAll(filepath.Join(dir, "dotfiles"), 0755)

		data, err := yaml.Marshal(cfg)
		if err != nil {
			return err
		}

		configPath := filepath.Join(dir, "config.yaml")
		if err := os.WriteFile(configPath, data, 0644); err != nil {
			return err
		}

		fmt.Printf("\nConfig written to %s\n", configPath)
		fmt.Printf("Add app configs to %s/apps/\n", dir)
		fmt.Printf("Add dotfiles to %s/dotfiles/\n", dir)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
