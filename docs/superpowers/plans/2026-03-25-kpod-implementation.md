# kpod Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go CLI tool that manages Kubernetes Pods as personal remote development environments.

**Architecture:** Cobra CLI with commands that shell out to kubectl. Config loaded from `~/.kpod/` via gopkg.in/yaml.v3. Pod spec rendered from embedded Go templates.

**Tech Stack:** Go 1.22+, cobra, gopkg.in/yaml.v3, text/template, os/exec

---

## File Structure

```
kpod/
├── main.go                    # Entry point — creates root command and executes
├── cmd/
│   ├── root.go                # Root cobra command, global flags (--verbose), config loading
│   ├── init_cmd.go            # `kpod init` — interactive config setup wizard
│   ├── create.go              # `kpod create` — render Pod template, kubectl apply, wait ready
│   ├── delete.go              # `kpod delete` — kubectl delete pod, wait gone
│   ├── status.go              # `kpod status` — kubectl get pod, parse phase
│   ├── console.go             # `kpod console` — kubectl exec -it, optional -- <cmd>
│   ├── install.go             # `kpod install` — run install commands + upload dotfiles
│   ├── setup.go               # `kpod setup <app>` — clone repo + run post_setup on Pod
│   ├── sync.go                # `kpod sync [app]` — tar-pipe local dir to Pod
│   ├── cp.go                  # `kpod cp` — kubectl cp wrapper with auto pod name
│   ├── tunnel.go              # `kpod tunnel` — kubectl port-forward
│   ├── history.go             # `kpod history backup/restore` — bash_history management
│   └── templates/
│       └── pod.yaml.tmpl     # Pod spec Go template (embedded via go:embed)
├── pkg/
│   ├── config/
│   │   └── config.go          # Load/save ~/.kpod/config.yaml and ~/.kpod/apps/*.yaml
│   ├── kube/
│   │   ├── kubectl.go         # Low-level kubectl command runner (exec, apply, delete, get, cp)
│   │   └── pod.go             # Pod lifecycle: create from template, wait ready, wait gone, status
│   └── sync/
│       └── sync.go            # tar-pipe sync: tar locally, pipe to kubectl exec tar xf
├── config.example.yaml        # Example global config
├── apps.example.yaml          # Example app config
├── .gitignore
├── go.mod
└── go.sum
```

---

## Task 1: Project Scaffolding + Root Command

**Files:**
- Create: `main.go`
- Create: `cmd/root.go`
- Create: `go.mod`
- Create: `.gitignore`

- [ ] **Step 1: Initialize Go module**

```bash
cd /Users/robin/GolandProjects/kpod
go mod init github.com/mgh3326/kpod
```

- [ ] **Step 2: Add dependencies**

```bash
cd /Users/robin/GolandProjects/kpod
go get github.com/spf13/cobra@latest
```

- [ ] **Step 3: Create .gitignore**

Create `.gitignore`:
```
kpod
*.exe
.DS_Store
```

- [ ] **Step 4: Create main.go**

```go
package main

import "github.com/mgh3326/kpod/cmd"

func main() {
	cmd.Execute()
}
```

- [ ] **Step 5: Create cmd/root.go**

```go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var verbose bool

var rootCmd = &cobra.Command{
	Use:   "kpod",
	Short: "Manage Kubernetes Pods as personal dev environments",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}
```

- [ ] **Step 6: Verify it builds and runs**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod --help
```

Expected: Help output showing "Manage Kubernetes Pods as personal dev environments"

- [ ] **Step 7: Commit**

```bash
git add main.go cmd/root.go go.mod go.sum .gitignore
git commit -m "feat: scaffold project with root cobra command"
```

---

## Task 2: Config Package

**Files:**
- Create: `pkg/config/config.go`
- Create: `pkg/config/config_test.go`
- Create: `config.example.yaml`
- Create: `apps.example.yaml`

- [ ] **Step 1: Write test for config loading**

```go
// pkg/config/config_test.go
package config

import (
	"os"
	"path/filepath"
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
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/config/ -v
```

Expected: FAIL — package doesn't exist yet

- [ ] **Step 3: Implement config package**

```go
// pkg/config/config.go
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

func DefaultDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kpod")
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
```

- [ ] **Step 4: Add yaml dependency and run tests**

```bash
cd /Users/robin/GolandProjects/kpod
go get gopkg.in/yaml.v3
go test ./pkg/config/ -v
```

Expected: PASS

- [ ] **Step 5: Create example config files**

Create `config.example.yaml`:
```yaml
# Global kpod config — copy to ~/.kpod/config.yaml
context: ""
namespace: ""
user: ""
image: ""
image_pull_policy: Always
secret: ""
service_account: ""
resources:
  cpu: 200m
  memory: 500Mi
dotfiles: []
install: []
```

Create `apps.example.yaml`:
```yaml
# App config example — copy to ~/.kpod/apps/<name>.yaml
name: myapp
repo: ""
submodules: false
remote_dir: /root/myapp
local_dir: ""
env: {}
ports:
  - 3000
post_setup: []
```

- [ ] **Step 6: Commit**

```bash
git add pkg/config/ config.example.yaml apps.example.yaml
git commit -m "feat: add config package with global and app config loading"
```

---

## Task 3: Kubectl Wrapper Package

**Files:**
- Create: `pkg/kube/kubectl.go`
- Create: `pkg/kube/kubectl_test.go`

- [ ] **Step 1: Write tests**

```go
// pkg/kube/kubectl_test.go
package kube

import (
	"testing"
)

func TestBuildArgs(t *testing.T) {
	k := &Kubectl{
		Context:   "test-ctx",
		Namespace: "test-ns",
	}

	args := k.buildArgs("get", "pod", "my-pod")
	expected := []string{"get", "pod", "my-pod", "--context=test-ctx", "-n", "test-ns"}

	if len(args) != len(expected) {
		t.Fatalf("expected %d args, got %d: %v", len(expected), len(args), args)
	}
	for i, a := range args {
		if a != expected[i] {
			t.Errorf("arg[%d]: expected '%s', got '%s'", i, expected[i], a)
		}
	}
}

func TestBuildExecArgs(t *testing.T) {
	k := &Kubectl{
		Context:   "ctx",
		Namespace: "ns",
	}

	args := k.buildExecArgs("my-pod", "main", true, "bash")
	// Should contain: exec, -it (interactive), my-pod, -c, main, --context, -n, --, bash
	hasIT := false
	hasBash := false
	for _, a := range args {
		if a == "-it" {
			hasIT = true
		}
		if a == "bash" {
			hasBash = true
		}
	}
	if !hasIT {
		t.Error("expected -it flag for interactive exec")
	}
	if !hasBash {
		t.Error("expected bash command")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/kube/ -v
```

Expected: FAIL

- [ ] **Step 3: Implement kubectl wrapper**

```go
// pkg/kube/kubectl.go
package kube

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type Kubectl struct {
	Context   string
	Namespace string
	Verbose   bool
}

func (k *Kubectl) buildArgs(args ...string) []string {
	result := append([]string{}, args...)
	if k.Context != "" {
		result = append(result, "--context="+k.Context)
	}
	if k.Namespace != "" {
		result = append(result, "-n", k.Namespace)
	}
	return result
}

func (k *Kubectl) buildExecArgs(pod, container string, interactive bool, command ...string) []string {
	args := []string{"exec"}
	if interactive {
		args = append(args, "-it")
	} else {
		args = append(args, "-i")
	}
	args = append(args, pod, "-c", container)
	if k.Context != "" {
		args = append(args, "--context="+k.Context)
	}
	if k.Namespace != "" {
		args = append(args, "-n", k.Namespace)
	}
	args = append(args, "--")
	args = append(args, command...)
	return args
}

// Run executes kubectl with args, streams stdout/stderr to os.Stdout/os.Stderr.
func (k *Kubectl) Run(args ...string) error {
	fullArgs := k.buildArgs(args...)
	if k.Verbose {
		fmt.Fprintf(os.Stderr, "> kubectl %s\n", strings.Join(fullArgs, " "))
	}
	cmd := exec.Command("kubectl", fullArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RunCapture executes kubectl and returns stdout as string.
func (k *Kubectl) RunCapture(args ...string) (string, error) {
	fullArgs := k.buildArgs(args...)
	if k.Verbose {
		fmt.Fprintf(os.Stderr, "> kubectl %s\n", strings.Join(fullArgs, " "))
	}
	cmd := exec.Command("kubectl", fullArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Exec runs a command on the pod interactively (attaches stdin/stdout/stderr).
func (k *Kubectl) Exec(pod, container string, interactive bool, command ...string) error {
	args := k.buildExecArgs(pod, container, interactive, command...)
	if k.Verbose {
		fmt.Fprintf(os.Stderr, "> kubectl %s\n", strings.Join(args, " "))
	}
	cmd := exec.Command("kubectl", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// ExecPipe runs a command on the pod with a piped stdin reader.
func (k *Kubectl) ExecPipe(pod, container string, stdin io.Reader, command ...string) error {
	args := k.buildExecArgs(pod, container, false, command...)
	if k.Verbose {
		fmt.Fprintf(os.Stderr, "> kubectl %s\n", strings.Join(args, " "))
	}
	cmd := exec.Command("kubectl", args...)
	cmd.Stdin = stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Apply applies a YAML manifest from a byte slice.
func (k *Kubectl) Apply(manifest []byte) error {
	fullArgs := k.buildArgs("apply", "-f", "-")
	if k.Verbose {
		fmt.Fprintf(os.Stderr, "> kubectl %s\n", strings.Join(fullArgs, " "))
	}
	cmd := exec.Command("kubectl", fullArgs...)
	cmd.Stdin = bytes.NewReader(manifest)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// PortForward starts port forwarding.
func (k *Kubectl) PortForward(pod string, ports string) error {
	return k.Run("port-forward", pod, ports)
}

// Cp copies files to/from pod.
func (k *Kubectl) Cp(src, dest string) error {
	return k.Run("cp", src, dest, "-c", "main")
}
```

- [ ] **Step 4: Run tests**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/kube/ -v
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/kube/
git commit -m "feat: add kubectl wrapper package"
```

---

## Task 4: Pod Lifecycle (create, delete, status)

**Files:**
- Create: `pkg/kube/pod.go`
- Create: `cmd/templates/pod.yaml.tmpl`
- Create: `cmd/create.go`
- Create: `cmd/delete.go`
- Create: `cmd/status.go`

- [ ] **Step 1: Write Pod template**

Create `cmd/templates/pod.yaml.tmpl`:
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{ .PodName }}
  namespace: {{ .Namespace }}
spec:
  serviceAccountName: {{ .ServiceAccount }}
  containers:
  - name: main
    image: {{ .Image }}
    imagePullPolicy: {{ .ImagePullPolicy }}
    command: [sh, -c, "sleep infinity"]
    {{- if .Env }}
    env:
    {{- range $key, $value := .Env }}
    - name: {{ $key }}
      value: "{{ $value }}"
    {{- end }}
    {{- end }}
    envFrom:
    - secretRef:
        name: {{ .Secret }}
    resources:
      requests:
        cpu: {{ .Resources.CPU }}
        memory: {{ .Resources.Memory }}
```

- [ ] **Step 2: Write pod.go with template rendering and status polling**

```go
// pkg/kube/pod.go
package kube

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"
)

type PodSpec struct {
	PodName         string
	Namespace       string
	ServiceAccount  string
	Image           string
	ImagePullPolicy string
	Secret          string
	Env             map[string]string
	Resources       struct {
		CPU    string
		Memory string
	}
}

func RenderPodTemplate(tmpl string, spec *PodSpec) ([]byte, error) {
	t, err := template.New("pod").Parse(tmpl)
	if err != nil {
		return nil, fmt.Errorf("parsing template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, spec); err != nil {
		return nil, fmt.Errorf("rendering template: %w", err)
	}
	return buf.Bytes(), nil
}

type PodStatus string

const (
	StatusPending  PodStatus = "Pending"
	StatusRunning  PodStatus = "Running"
	StatusFailed   PodStatus = "Failed"
	StatusUnknown  PodStatus = "Unknown"
	StatusGone     PodStatus = "Gone"
)

func (k *Kubectl) GetPodStatus(podName string) (PodStatus, error) {
	out, err := k.RunCapture("get", "pod", podName, "-o", "jsonpath={.status.phase}")
	if err != nil {
		if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "not found") {
			return StatusGone, nil
		}
		return StatusUnknown, err
	}
	switch PodStatus(out) {
	case StatusPending, StatusRunning, StatusFailed:
		return PodStatus(out), nil
	default:
		return StatusUnknown, nil
	}
}

func (k *Kubectl) WaitForRunning(podName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		status, err := k.GetPodStatus(podName)
		if err != nil {
			return err
		}
		fmt.Printf("  status: %s\n", status)
		if status == StatusRunning {
			return nil
		}
		if status == StatusFailed {
			return fmt.Errorf("pod entered Failed state")
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("timeout waiting for pod to be Running")
}

func (k *Kubectl) WaitForGone(podName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		status, err := k.GetPodStatus(podName)
		if err != nil && status != StatusGone {
			return err
		}
		fmt.Printf("  status: %s\n", status)
		if status == StatusGone {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("timeout waiting for pod to be deleted")
}
```

- [ ] **Step 3: Implement create, delete, status commands**

Create `cmd/create.go`:
```go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

Create `cmd/delete.go`:
```go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

Create `cmd/status.go`:
```go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

- [ ] **Step 4: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod create --help && ./kpod delete --help && ./kpod status --help
```

Expected: Help output for each command

- [ ] **Step 5: Commit**

```bash
git add cmd/create.go cmd/delete.go cmd/status.go pkg/kube/pod.go cmd/templates/
git commit -m "feat: add create, delete, status commands with Pod lifecycle management"
```

---

## Task 5: Console Command

**Files:**
- Create: `cmd/console.go`

- [ ] **Step 1: Implement console command**

```go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod console --help
```

Expected: Help output showing "Open interactive shell or run a command on Pod"

- [ ] **Step 3: Commit**

```bash
git add cmd/console.go
git commit -m "feat: add console command for interactive Pod access"
```

---

## Task 6: Init Command

**Files:**
- Create: `cmd/init_cmd.go`

- [ ] **Step 1: Implement init command**

```go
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
		dir := config.DefaultDir()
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
```

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod init --help
```

- [ ] **Step 3: Commit**

```bash
git add cmd/init_cmd.go
git commit -m "feat: add init command for interactive config setup"
```

---

## Task 7: Install Command

**Files:**
- Create: `cmd/install.go`

- [ ] **Step 1: Implement install command**

```go
package cmd

import (
	"fmt"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Bootstrap Pod environment (packages, dotfiles)",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.DefaultDir())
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
			dotfilesDir := config.DefaultDir() + "/dotfiles"
			for _, df := range cfg.Dotfiles {
				src := dotfilesDir + "/" + df.Src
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
```

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod install --help
```

- [ ] **Step 3: Commit**

```bash
git add cmd/install.go
git commit -m "feat: add install command for Pod environment bootstrap"
```

---

## Task 8: Setup Command

**Files:**
- Create: `cmd/setup.go`

- [ ] **Step 1: Implement setup command**

```go
package cmd

import (
	"fmt"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup <app>",
	Short: "Clone and setup an app on the Pod",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		appName := args[0]

		cfg, err := config.Load(config.DefaultDir())
		if err != nil {
			return err
		}

		app, ok := cfg.Apps[appName]
		if !ok {
			return fmt.Errorf("app '%s' not found in ~/.kpod/apps/", appName)
		}

		remoteDir := app.RemoteDir
		if remoteDir == "" {
			remoteDir = "/root/" + app.Name
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}
		podName := cfg.PodName()

		// Clone repo
		fmt.Printf("Cloning %s...\n", app.Repo)
		cloneCmd := fmt.Sprintf("rm -rf %s && git clone %s %s", remoteDir, app.Repo, remoteDir)
		if err := k.Exec(podName, "main", false, "bash", "-c", cloneCmd); err != nil {
			return fmt.Errorf("clone failed: %w", err)
		}

		// Init submodules
		if app.Submodules {
			fmt.Println("Initializing submodules...")
			subCmd := fmt.Sprintf("cd %s && git submodule init && git submodule update", remoteDir)
			if err := k.Exec(podName, "main", false, "bash", "-c", subCmd); err != nil {
				return fmt.Errorf("submodule init failed: %w", err)
			}
		}

		// Run post_setup commands
		for i, setupCmd := range app.PostSetup {
			fmt.Printf("[%d/%d] %s\n", i+1, len(app.PostSetup), setupCmd)
			fullCmd := fmt.Sprintf("cd %s && %s", remoteDir, setupCmd)
			if err := k.Exec(podName, "main", false, "bash", "-c", fullCmd); err != nil {
				return fmt.Errorf("post_setup command failed: %w", err)
			}
		}

		fmt.Printf("Setup %s complete.\n", appName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
}
```

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod setup --help
```

- [ ] **Step 3: Commit**

```bash
git add cmd/setup.go
git commit -m "feat: add setup command for app cloning and dependency installation"
```

---

## Task 9: Sync Command (tar-pipe)

**Files:**
- Create: `pkg/sync/sync.go`
- Create: `pkg/sync/sync_test.go`
- Create: `cmd/sync.go`

- [ ] **Step 1: Write test for tar command construction**

```go
// pkg/sync/sync_test.go
package sync

import (
	"testing"
)

func TestBuildTarArgs(t *testing.T) {
	args := buildTarArgs("/home/user/myapp")
	// Should produce: cf - --exclude=.git -C /home/user/myapp .
	hasExclude := false
	hasDir := false
	for i, a := range args {
		if a == "--exclude=.git" {
			hasExclude = true
		}
		if a == "-C" && i+1 < len(args) && args[i+1] == "/home/user/myapp" {
			hasDir = true
		}
	}
	if !hasExclude {
		t.Error("expected --exclude=.git")
	}
	if !hasDir {
		t.Error("expected -C /home/user/myapp")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/sync/ -v
```

Expected: FAIL

- [ ] **Step 3: Implement sync package**

```go
// pkg/sync/sync.go
package sync

import (
	"fmt"
	"os/exec"

	"github.com/mgh3326/kpod/pkg/kube"
)

func buildTarArgs(localDir string) []string {
	return []string{"cf", "-", "--exclude=.git", "-C", localDir, "."}
}

// TarPipe syncs localDir to remoteDir on the pod via tar pipe.
func TarPipe(k *kube.Kubectl, podName, localDir, remoteDir string) error {
	tarArgs := buildTarArgs(localDir)
	tarCmd := exec.Command("tar", tarArgs...)

	extractCmd := fmt.Sprintf("tar xf - -C %s", remoteDir)

	fmt.Printf("Syncing %s → %s:%s\n", localDir, podName, remoteDir)

	// Get tar stdout pipe
	tarOut, err := tarCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("tar pipe: %w", err)
	}

	if err := tarCmd.Start(); err != nil {
		return fmt.Errorf("tar start: %w", err)
	}

	// Pipe tar output into kubectl exec
	if err := k.ExecPipe(podName, "main", tarOut, "bash", "-c", extractCmd); err != nil {
		tarCmd.Wait()
		return fmt.Errorf("kubectl exec: %w", err)
	}

	if err := tarCmd.Wait(); err != nil {
		return fmt.Errorf("tar wait: %w", err)
	}

	fmt.Println("Sync complete.")
	return nil
}
```

- [ ] **Step 4: Run tests**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/sync/ -v
```

Expected: PASS

- [ ] **Step 5: Implement sync command**

```go
// cmd/sync.go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/mgh3326/kpod/pkg/sync"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync [app]",
	Short: "Sync local code to Pod via tar-pipe",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.DefaultDir())
		if err != nil {
			return err
		}

		// Determine which app to sync
		var app *config.App
		if len(args) > 0 {
			var ok bool
			app, ok = cfg.Apps[args[0]]
			if !ok {
				return fmt.Errorf("app '%s' not found in ~/.kpod/apps/", args[0])
			}
		} else {
			// Auto-detect from current directory name
			cwd, _ := os.Getwd()
			dirName := filepath.Base(cwd)
			if a, ok := cfg.Apps[dirName]; ok {
				app = a
			} else if len(cfg.Apps) == 1 {
				for _, a := range cfg.Apps {
					app = a
				}
			} else {
				return fmt.Errorf("could not detect app from directory '%s', specify one: kpod sync <app>", dirName)
			}
		}

		localDir := app.LocalDir
		if localDir == "" {
			return fmt.Errorf("local_dir not set for app '%s'", app.Name)
		}
		localDir, _ = filepath.Abs(localDir)

		remoteDir := app.RemoteDir
		if remoteDir == "" {
			remoteDir = "/root/" + app.Name
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}
		return sync.TarPipe(k, cfg.PodName(), localDir, remoteDir)
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
```

- [ ] **Step 6: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod sync --help
```

- [ ] **Step 7: Commit**

```bash
git add pkg/sync/ cmd/sync.go
git commit -m "feat: add sync command with tar-pipe code synchronization"
```

---

## Task 10: Cp, Tunnel, History Commands

**Files:**
- Create: `cmd/cp.go`
- Create: `cmd/tunnel.go`
- Create: `cmd/history.go`

- [ ] **Step 1: Implement cp command**

```go
// cmd/cp.go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

- [ ] **Step 2: Implement tunnel command**

```go
// cmd/tunnel.go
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
		cfg, err := config.Load(config.DefaultDir())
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
```

- [ ] **Step 3: Implement history command**

```go
// cmd/history.go
package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/mgh3326/kpod/pkg/config"
	"github.com/mgh3326/kpod/pkg/kube"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Manage bash history (backup/restore)",
}

var historyBackupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Backup Pod bash_history to local",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.DefaultDir())
		if err != nil {
			return err
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		dest := filepath.Join(config.DefaultDir(), "bash_history")
		src := cfg.PodName() + ":/root/.bash_history"

		fmt.Println("Backing up bash_history...")
		return k.Cp(src, dest)
	},
}

var historyRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore bash_history to Pod",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.DefaultDir())
		if err != nil {
			return err
		}

		k := &kube.Kubectl{Context: cfg.Context, Namespace: cfg.Namespace, Verbose: verbose}

		src := filepath.Join(config.DefaultDir(), "bash_history")
		dest := cfg.PodName() + ":/root/.bash_history"

		fmt.Println("Restoring bash_history...")
		return k.Cp(src, dest)
	},
}

func init() {
	historyCmd.AddCommand(historyBackupCmd)
	historyCmd.AddCommand(historyRestoreCmd)
	rootCmd.AddCommand(historyCmd)
}
```

- [ ] **Step 4: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod cp --help && ./kpod tunnel --help && ./kpod history --help
```

- [ ] **Step 5: Commit**

```bash
git add cmd/cp.go cmd/tunnel.go cmd/history.go
git commit -m "feat: add cp, tunnel, history commands"
```

---

## Task 11: README + Final Polish

**Files:**
- Create: `README.md`

- [ ] **Step 1: Create README**

```markdown
# kpod

A CLI tool that manages Kubernetes Pods as personal remote development environments.

## Install

```bash
go install github.com/mgh3326/kpod@latest
```

Or build from source:

```bash
git clone https://github.com/mgh3326/kpod.git
cd kpod
go build -o kpod .
```

## Quick Start

```bash
# 1. Initialize config
kpod init

# 2. Add app config
# Edit ~/.kpod/apps/<name>.yaml (see apps.example.yaml)

# 3. Create Pod
kpod create

# 4. Bootstrap environment
kpod install

# 5. Setup app
kpod setup <app>

# 6. Connect
kpod console
```

## Commands

| Command | Description |
|---------|-------------|
| `kpod init` | Interactive config setup |
| `kpod create` | Create Pod, wait for readiness |
| `kpod delete` | Delete Pod |
| `kpod status` | Show Pod status |
| `kpod console` | Interactive shell into Pod |
| `kpod console -- <cmd>` | Run command on Pod |
| `kpod install` | Bootstrap packages and dotfiles |
| `kpod setup <app>` | Clone and setup an app |
| `kpod sync [app]` | Sync local code to Pod |
| `kpod cp <src> <dest>` | Copy files (prefix `pod:` for remote) |
| `kpod tunnel [local:]remote` | Port-forward |
| `kpod history backup` | Backup bash_history |
| `kpod history restore` | Restore bash_history |

## Configuration

All config lives in `~/.kpod/` (never committed to the repo).

```
~/.kpod/
├── config.yaml       # Global config (context, namespace, image, etc.)
├── apps/
│   └── <name>.yaml   # Per-app config (repo, env, ports, etc.)
├── dotfiles/         # Dotfiles uploaded on `kpod install`
│   ├── bashrc
│   ├── gitconfig
│   └── screenrc
└── bash_history      # Backed up history
```

See `config.example.yaml` and `apps.example.yaml` for config format.

## Secret Management

Secrets are stored in Kubernetes Secrets and injected via `envFrom.secretRef`. No secrets are stored in config files or in this repository.
```

- [ ] **Step 2: Run full build and verify all commands**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && ./kpod --help
```

Expected: All commands listed in help output

- [ ] **Step 3: Run all tests**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./... -v
```

Expected: All tests PASS

- [ ] **Step 4: Commit**

```bash
git add README.md
git commit -m "docs: add README with usage and configuration guide"
```

- [ ] **Step 5: Push to GitHub**

```bash
cd /Users/robin/GolandProjects/kpod
git push origin main
```
