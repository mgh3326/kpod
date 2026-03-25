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
