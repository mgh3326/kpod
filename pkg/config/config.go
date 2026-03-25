package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Context         string            `yaml:"context"`
	Namespace       string            `yaml:"namespace"`
	User            string            `yaml:"user"`
	Image           string            `yaml:"image"`
	ImagePullPolicy string            `yaml:"image_pull_policy"`
	Secret          string            `yaml:"secret"`
	ServiceAccount  string            `yaml:"service_account"`
	Resources       Resources         `yaml:"resources"`
	Dotfiles        []DotfileMapping  `yaml:"dotfiles"`
	Install         []string          `yaml:"install"`
	Apps            map[string]*App   `yaml:"-"`
}

type Resources struct {
	CPU    string `yaml:"cpu"`
	Memory string `yaml:"memory"`
}

type DotfileMapping struct {
	Src  string `yaml:"src"`
	Dest string `yaml:"dest"`
}

type App struct {
	Name       string            `yaml:"name"`
	Repo       string            `yaml:"repo"`
	Submodules bool              `yaml:"submodules"`
	RemoteDir  string            `yaml:"remote_dir"`
	LocalDir   string            `yaml:"local_dir"`
	Env        map[string]string `yaml:"env"`
	Ports      []int             `yaml:"ports"`
	PostSetup  []string          `yaml:"post_setup"`
}

func (c *Config) PodName() string {
	return c.User + "-job"
}

func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".kpod"), nil
}
func Load(dir string) (*Config, error) {
	cfg := &Config{
		ImagePullPolicy: "Always",
		Apps:            make(map[string]*App),
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		return nil, fmt.Errorf("reading config.yaml: %w", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config.yaml: %w", err)
	}

	cfg.Apps = make(map[string]*App)
	appsDir := filepath.Join(dir, "apps")
	entries, err := os.ReadDir(appsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading apps dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		appData, err := os.ReadFile(filepath.Join(appsDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("reading app config %s: %w", entry.Name(), err)
		}
		app := &App{}
		if err := yaml.Unmarshal(appData, app); err != nil {
			return nil, fmt.Errorf("parsing app config %s: %w", entry.Name(), err)
		}
		if app.Name == "" {
			app.Name = entry.Name()[:len(entry.Name())-5] // strip .yaml
		}
		cfg.Apps[app.Name] = app
	}

	return cfg, nil
}
