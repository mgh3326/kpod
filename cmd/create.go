package cmd

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

//go:embed templates/pod.yaml.tmpl
var podTemplate string

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create development Pod",
	RunE: func(cmd *cobra.Command, args []string) error {
		configDir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		cfg, err := config.Load(configDir)
		if err != nil {
			return err
		}

		// Merge env from all apps
		env := make(map[string]string)
		for _, app := range cfg.Apps {
			for k, v := range app.Env {
				env[k] = v
			}
		}

		spec := &kube.PodSpec{
			PodName:         cfg.PodName(),
			Namespace:       cfg.Namespace,
			ServiceAccount:  cfg.ServiceAccount,
			Image:           cfg.Image,
			ImagePullPolicy: cfg.ImagePullPolicy,
			Secret:          cfg.Secret,
			Env:             env,
		}
		spec.Resources.CPU = cfg.Resources.CPU
		spec.Resources.Memory = cfg.Resources.Memory

		manifest, err := kube.RenderPodTemplate(podTemplate, spec)
		if err != nil {
			return err
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		fmt.Println("Creating pod", cfg.PodName())
		if err := k.Apply(manifest); err != nil {
			return err
		}

		fmt.Println("Waiting for pod to be ready...")
		return k.WaitForRunning(cfg.PodName(), 120*time.Second)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
