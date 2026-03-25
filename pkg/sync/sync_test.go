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
