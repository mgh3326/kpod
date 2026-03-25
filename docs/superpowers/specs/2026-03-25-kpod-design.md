# kpod Design Spec

## Overview

kpod is a Go CLI tool that creates and manages Kubernetes Pods as personal remote development environments. It replaces the existing Ruby-based argo project with a cleaner architecture, proper secret management, and rsync-based code synchronization.

## Goals

- Manage K8s Pod lifecycle (create, delete, status)
- Interactive console access via `kubectl exec`
- rsync-based local-to-Pod code synchronization
- App-agnostic: support multiple apps via config files
- No secrets in the repository — all secrets via K8s Secrets
- Public-repo safe — sensitive config lives in `~/.kpod/` only

## Non-Goals

- IDE remote integration (SSH/Gateway)
- Multi-user or team features
- CI/CD pipeline integration

## Commands

| Command | Description |
|---------|-------------|
| `kpod init` | Interactive setup, generates `~/.kpod/config.yaml` |
| `kpod create` | Create Pod via `kubectl apply`, wait for readiness |
| `kpod delete` | Delete Pod, wait until gone |
| `kpod status` | Show Pod status |
| `kpod console` | `kubectl exec -it` into Pod (interactive shell) |
| `kpod console -- <cmd>` | Run a single command on Pod (non-interactive) |
| `kpod install` | Bootstrap Pod environment (packages, dotfiles, tools) |
| `kpod setup <app>` | Clone app repo + install dependencies on Pod |
| `kpod sync [app]` | Sync local code to Pod via tar-pipe |
| `kpod cp <src> <dest>` | Copy individual files to/from Pod (prefix `pod:` for remote) |
| `kpod tunnel [local:]remote` | Port-forward to Pod |
| `kpod history backup` | Backup Pod bash_history to local |
| `kpod history restore` | Restore bash_history to Pod |

## Configuration

All config lives in `~/.kpod/` (never in the repo).

### Global config: `~/.kpod/config.yaml`

```yaml
context: ""           # K8s context
namespace: ""         # K8s namespace
user: ""              # Username (Pod name: <user>-job)
image: ""             # Container image
image_pull_policy: Always
secret: ""            # K8s Secret name for envFrom
service_account: ""   # K8s ServiceAccount name
resources:
  cpu: 200m
  memory: 500Mi
dotfiles:             # Files to upload on `kpod install`
  - src: bashrc       # relative to ~/.kpod/dotfiles/
    dest: /root/.bashrc
  - src: gitconfig
    dest: /root/.gitconfig
  - src: screenrc
    dest: /root/.screenrc
  - src: gemrc
    dest: /root/.gemrc
install:              # Commands to run on `kpod install`
  - apt-get update && apt-get upgrade -y
  - apt-get --assume-yes install build-essential curl vim git screen
```

### App config: `~/.kpod/apps/<name>.yaml`

```yaml
name: ""              # App name
repo: ""              # Git repo URL
submodules: true      # Whether to init submodules
remote_dir: ""        # Remote directory (default: /root/<name>)
local_dir: ""         # Local directory to sync from
env:                  # Non-secret environment variables
  RAILS_ENV: staging
  DD_TRACE_ENABLED: "false"
  WEB_CONCURRENCY: "3"
ports:                # Default ports for `kpod tunnel`
  - 3000
post_setup:           # Commands to run after clone
  - mkdir -p tmp/pids
  - bundle install
```

### Dotfiles directory: `~/.kpod/dotfiles/`

```
~/.kpod/dotfiles/
├── bashrc            # No secrets — env vars come from K8s Secret
├── gitconfig
├── screenrc
└── gemrc
```

### Repo includes only examples

```yaml
# config.example.yaml — shows structure, no real values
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

```yaml
# apps/example.yaml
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

## Secret Management

- All secrets stored in K8s Secret (referenced by name in config)
- Pod spec references the secret by name via `envFrom.secretRef`
- No secret values in repo, config files, or bashrc
- Secret creation/update is done via `kubectl` outside of kpod
- Non-secret config values (RAILS_ENV, feature flags) go in app config `env` field

### Migration from argo

The existing argo project has secrets scattered across source files and config.

Migration steps:
1. Audit all env vars — categorize as secret vs config
2. Ensure all secret values exist in the K8s Secret
3. Move non-secret env vars to app config `env` field
4. Validate after migration: `kpod console -- env | grep KEY_NAME`
5. Rotate all credentials that were committed to the old repo

## Pod Spec

Generated from a Go template at create time:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{ .User }}-job
  namespace: {{ .Namespace }}
spec:
  serviceAccountName: {{ .ServiceAccount }}
  containers:
  - name: main
    image: {{ .Image }}
    imagePullPolicy: {{ .ImagePullPolicy }}
    command: [sh, -c, "sleep infinity"]
    env:
    {{- range $key, $value := .Env }}
    - name: {{ $key }}
      value: "{{ $value }}"
    {{- end }}
    envFrom:
    - secretRef:
        name: {{ .Secret }}
    resources:
      requests:
        cpu: {{ .Resources.CPU }}
        memory: {{ .Resources.Memory }}
```

Note: Bare Pods do not support PodDisruptionBudgets (PDBs require a controller like Deployment). The dev Pod may be evicted during cluster node drains. This is an accepted trade-off for simplicity. If eviction becomes a problem, consider wrapping in a Deployment with replicas: 1.

## Pod Lifecycle

### create
1. Render Pod spec from template + config
2. `kubectl apply -f`
3. Poll Pod status until Running and container ready (timeout: 120s)
4. Print status

### delete
1. `kubectl delete pod`
2. Poll until Pod is gone (timeout: 60s)

## Code Sync

`kpod sync [app]` synchronizes a local app directory to the Pod using tar-pipe over kubectl exec. No dependencies required on the Pod side.

```
tar cf - --exclude=.git -C <local_dir> . | kubectl exec -i <pod> -c main -- tar xf - -C <remote_dir>
```

- Syncs the entire directory tree including submodules (filesystem-level, no git awareness needed)
- Excludes `.git/` directories
- No rsync or other tools needed on the Pod
- App name is optional — defaults to the current directory name, matched against `~/.kpod/apps/`

## File Copy

`kpod cp` for individual file transfers:

```bash
kpod cp ./local-file.txt pod:/root/myapp/file.txt    # local → Pod
kpod cp pod:/root/myapp/log/app.log ./app.log        # Pod → local
```

Wraps `kubectl cp` with auto-resolved Pod name from config.

## Project Structure

```
kpod/
├── cmd/
│   ├── root.go          # cobra root + config loading
│   ├── init.go          # kpod init (interactive config setup)
│   ├── create.go        # kpod create
│   ├── delete.go        # kpod delete
│   ├── status.go        # kpod status
│   ├── console.go       # kpod console
│   ├── install.go       # kpod install (bootstrap environment)
│   ├── setup.go         # kpod setup <app>
│   ├── sync.go          # kpod sync
│   ├── cp.go            # kpod cp
│   ├── tunnel.go        # kpod tunnel
│   └── history.go       # kpod history backup/restore
├── pkg/
│   ├── kube/
│   │   ├── pod.go       # Pod create/delete/status/wait
│   │   └── exec.go      # kubectl exec wrapper
│   ├── sync/
│   │   └── sync.go      # tar-pipe sync logic
│   └── config/
│       └── config.go    # ~/.kpod/ config loading
├── templates/
│   └── pod.yaml.tmpl    # Pod spec Go template
├── config.example.yaml  # Example global config
├── apps.example.yaml    # Example app config
├── main.go              # Entry point
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

## Dependencies

- Go 1.22+
- [cobra](https://github.com/spf13/cobra) — CLI framework
- [viper](https://github.com/spf13/viper) — config loading (YAML)
- kubectl — must be installed and configured on the user's machine

## Key Design Decisions

1. **Go over Ruby** — K8s ecosystem native, single binary distribution, easier for public contributors
2. **Pure kubectl over Argo Workflow** — removes Argo dependency, simpler Pod spec, works on any K8s cluster
3. **tar-pipe over git patch** — simpler, faster, no git staging required, handles submodules transparently, no Pod-side dependencies
4. **Config in ~/.kpod/ not in repo** — public-repo safe, no accidental secret exposure
5. **App config files** — extensible to multiple apps without code changes
6. **Dotfiles in ~/.kpod/dotfiles/** — no secrets in dotfiles, managed separately from repo
7. **imagePullPolicy: Always** — ensures latest image on mutable tags
8. **No PDB** — accepted trade-off for bare Pod simplicity; document workaround if needed
