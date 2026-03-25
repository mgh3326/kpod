# kpod Improvements Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Harden kpod with error handling, safety guards, missing tests, and code quality fixes.

**Architecture:** No structural changes — targeted fixes to existing files.

**Tech Stack:** Go, existing dependencies only

---

## Task 1: Fix `DefaultDir()` error handling

**Files:**
- Modify: `pkg/config/config.go:50-53`
- Modify: `pkg/config/config_test.go`

- [ ] **Step 1: Write test for DefaultDir error propagation**

Add to `pkg/config/config_test.go`:
```go
func TestDefaultDir(t *testing.T) {
	dir := DefaultDir()
	if dir == "" {
		t.Error("DefaultDir should not return empty string")
	}
	if !filepath.IsAbs(dir) {
		t.Errorf("DefaultDir should return absolute path, got '%s'", dir)
	}
	if !strings.HasSuffix(dir, ".kpod") {
		t.Errorf("DefaultDir should end with .kpod, got '%s'", dir)
	}
}
```

- [ ] **Step 2: Run test**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/config/ -v -run TestDefaultDir
```

Expected: PASS (currently works because $HOME is set)

- [ ] **Step 3: Fix DefaultDir to return error**

In `pkg/config/config.go`, change `DefaultDir` to return an error:

```go
func DefaultDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}
	return filepath.Join(home, ".kpod"), nil
}
```

- [ ] **Step 4: Update all callers of DefaultDir**

Every `cmd/*.go` file that calls `config.DefaultDir()` needs to handle the error:

```go
// Before:
cfg, err := config.Load(config.DefaultDir())

// After:
configDir, err := config.DefaultDir()
if err != nil {
    return err
}
cfg, err := config.Load(configDir)
```

Files to update:
- `cmd/create.go`
- `cmd/delete.go`
- `cmd/status.go`
- `cmd/console.go`
- `cmd/install.go`
- `cmd/setup.go`
- `cmd/sync.go`
- `cmd/cp.go`
- `cmd/tunnel.go`
- `cmd/history.go`
- `cmd/init_cmd.go`

- [ ] **Step 5: Update test to use the new signature**

```go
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
```

- [ ] **Step 6: Run all tests**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && go test ./... -v
```

Expected: ALL PASS

- [ ] **Step 7: Commit**

```bash
cd /Users/robin/GolandProjects/kpod
git add pkg/config/ cmd/
git commit -m "fix: handle error from DefaultDir instead of silently ignoring"
```

---

## Task 2: Add Pod template rendering test

**Files:**
- Modify: `pkg/kube/pod.go` (read only — no changes)
- Create: `pkg/kube/pod_test.go`

- [ ] **Step 1: Write template rendering test**

Create `pkg/kube/pod_test.go`:
```go
package kube

import (
	"strings"
	"testing"
)

func TestRenderPodTemplate(t *testing.T) {
	tmpl := `apiVersion: v1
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
        memory: {{ .Resources.Memory }}`

	spec := &PodSpec{
		PodName:         "test-job",
		Namespace:       "test-ns",
		ServiceAccount:  "test-sa",
		Image:           "myimage:latest",
		ImagePullPolicy: "Always",
		Secret:          "my-secret",
		Env:             map[string]string{"RAILS_ENV": "staging"},
	}
	spec.Resources.CPU = "200m"
	spec.Resources.Memory = "500Mi"

	result, err := RenderPodTemplate(tmpl, spec)
	if err != nil {
		t.Fatalf("RenderPodTemplate failed: %v", err)
	}

	output := string(result)

	checks := []struct {
		label    string
		contains string
	}{
		{"pod name", "name: test-job"},
		{"namespace", "namespace: test-ns"},
		{"service account", "serviceAccountName: test-sa"},
		{"image", "image: myimage:latest"},
		{"image pull policy", "imagePullPolicy: Always"},
		{"secret ref", "name: my-secret"},
		{"cpu", "cpu: 200m"},
		{"memory", "memory: 500Mi"},
		{"env key", "name: RAILS_ENV"},
		{"env value", `value: "staging"`},
		{"sleep command", "sleep infinity"},
	}

	for _, c := range checks {
		if !strings.Contains(output, c.contains) {
			t.Errorf("expected output to contain %s (%q), got:\n%s", c.label, c.contains, output)
		}
	}
}

func TestRenderPodTemplateWithoutEnv(t *testing.T) {
	tmpl := `apiVersion: v1
kind: Pod
metadata:
  name: {{ .PodName }}
spec:
  containers:
  - name: main
    {{- if .Env }}
    env:
    {{- range $key, $value := .Env }}
    - name: {{ $key }}
    {{- end }}
    {{- end }}
    envFrom:
    - secretRef:
        name: {{ .Secret }}`

	spec := &PodSpec{
		PodName: "test-job",
		Secret:  "my-secret",
		Env:     nil,
	}

	result, err := RenderPodTemplate(tmpl, spec)
	if err != nil {
		t.Fatalf("RenderPodTemplate failed: %v", err)
	}

	output := string(result)
	if strings.Contains(output, "env:") {
		t.Error("expected no env section when Env is nil")
	}
}

func TestRenderPodTemplateInvalidTemplate(t *testing.T) {
	_, err := RenderPodTemplate("{{ .Invalid", &PodSpec{})
	if err == nil {
		t.Error("expected error for invalid template")
	}
}
```

- [ ] **Step 2: Run tests**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./pkg/kube/ -v
```

Expected: ALL PASS

- [ ] **Step 3: Commit**

```bash
cd /Users/robin/GolandProjects/kpod
git add pkg/kube/pod_test.go
git commit -m "test: add Pod template rendering tests"
```

---

## Task 3: Add safety guard for `rm -rf` in setup command

**Files:**
- Modify: `cmd/setup.go:28-31,38`

- [ ] **Step 1: Add remoteDir validation**

In `cmd/setup.go`, after resolving `remoteDir`, add validation:

```go
		remoteDir := app.RemoteDir
		if remoteDir == "" {
			remoteDir = "/root/" + app.Name
		}

		// Safety guard: ensure remoteDir is absolute and under /root/
		if !strings.HasPrefix(remoteDir, "/root/") {
			return fmt.Errorf("remote_dir must be under /root/, got '%s'", remoteDir)
		}
		if remoteDir == "/root/" || remoteDir == "/root" {
			return fmt.Errorf("remote_dir cannot be /root/ itself")
		}
```

Add `"strings"` to the imports.

- [ ] **Step 2: Verify it builds**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod .
```

- [ ] **Step 3: Commit**

```bash
cd /Users/robin/GolandProjects/kpod
git add cmd/setup.go
git commit -m "fix: add safety guard for rm -rf in setup command"
```

---

## Task 4: Use `filepath.Join` in install.go

**Files:**
- Modify: `cmd/install.go:34-36`

- [ ] **Step 1: Fix path construction**

In `cmd/install.go`, replace string concatenation with `filepath.Join`:

```go
		// Upload dotfiles
		if len(cfg.Dotfiles) > 0 {
			fmt.Println("Uploading dotfiles...")
			configDir, err := config.DefaultDir()
			if err != nil {
				return err
			}
			dotfilesDir := filepath.Join(configDir, "dotfiles")
			for _, df := range cfg.Dotfiles {
				src := filepath.Join(dotfilesDir, df.Src)
				dest := podName + ":" + df.Dest
				fmt.Printf("  %s → %s\n", df.Src, df.Dest)
				if err := k.Cp(src, dest); err != nil {
					return fmt.Errorf("uploading dotfile %s: %w", df.Src, err)
				}
			}
		}
```

Add `"path/filepath"` to the imports.

Note: If Task 1 is already done, the `configDir` variable will already exist from the earlier `DefaultDir()` call. Reuse it instead of calling `DefaultDir()` again.

- [ ] **Step 2: Verify it builds and tests pass**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod . && go test ./... -v
```

Expected: ALL PASS

- [ ] **Step 3: Commit**

```bash
cd /Users/robin/GolandProjects/kpod
git add cmd/install.go
git commit -m "refactor: use filepath.Join for path construction in install command"
```

---

## Task 5: Final verification

- [ ] **Step 1: Run full build**

```bash
cd /Users/robin/GolandProjects/kpod
go build -o kpod .
```

- [ ] **Step 2: Run all tests**

```bash
cd /Users/robin/GolandProjects/kpod
go test ./... -v
```

- [ ] **Step 3: Run go vet**

```bash
cd /Users/robin/GolandProjects/kpod
go vet ./...
```

- [ ] **Step 4: Verify all commands show help**

```bash
cd /Users/robin/GolandProjects/kpod
./kpod --help
```

All 4 steps should succeed with no errors.
