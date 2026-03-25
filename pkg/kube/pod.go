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
