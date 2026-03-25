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
