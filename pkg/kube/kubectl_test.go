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
