package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()

	configYAML := `
context: test-context
namespace: test-ns
user: testuser
image: test-image:latest
image_pull_policy: Always
secret: test-secret
service_account: test-sa
resources:
  cpu: 200m
  memory: 500Mi
dotfiles: []
install: []
`
	os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configYAML), 0644)
	os.MkdirAll(filepath.Join(dir, "apps"), 0755)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Context != "test-context" {
		t.Errorf("expected context 'test-context', got '%s'", cfg.Context)
	}
	if cfg.User != "testuser" {
		t.Errorf("expected user 'testuser', got '%s'", cfg.User)
	}
	if cfg.Resources.CPU != "200m" {
		t.Errorf("expected cpu '200m', got '%s'", cfg.Resources.CPU)
	}
}

func TestLoadAppConfig(t *testing.T) {
	dir := t.TempDir()

	configYAML := `
context: ctx
namespace: ns
user: u
image: img
secret: sec
service_account: sa
`
	os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configYAML), 0644)

	appsDir := filepath.Join(dir, "apps")
	os.MkdirAll(appsDir, 0755)

	appYAML := `
name: myapp
repo: git@github.com:org/myapp.git
submodules: true
remote_dir: /root/myapp
local_dir: /home/user/myapp
env:
  RAILS_ENV: staging
ports:
  - 3000
post_setup:
  - bundle install
`
	os.WriteFile(filepath.Join(appsDir, "myapp.yaml"), []byte(appYAML), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	app, ok := cfg.Apps["myapp"]
	if !ok {
		t.Fatal("expected app 'myapp' to be loaded")
	}
	if app.Repo != "git@github.com:org/myapp.git" {
		t.Errorf("expected repo, got '%s'", app.Repo)
	}
	if app.Env["RAILS_ENV"] != "staging" {
		t.Errorf("expected RAILS_ENV=staging, got '%s'", app.Env["RAILS_ENV"])
	}
}

func TestPodName(t *testing.T) {
	cfg := &Config{User: "robin"}
	if cfg.PodName() != "robin-job" {
		t.Errorf("expected 'robin-job', got '%s'", cfg.PodName())
	}
}

func TestDefaultDir(t *testing.T) {
	dir, err := DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir failed: %v", err)
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("DefaultDir should return absolute path, got '%s'", dir)
	}
	if !strings.HasSuffix(dir, ".kpod") {
		t.Errorf("DefaultDir should end with .kpod, got '%s'", dir)
	}
}
