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
