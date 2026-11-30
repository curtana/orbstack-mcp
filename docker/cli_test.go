package docker

import (
	"context"
	"strings"
	"testing"
)

func TestNewCLINames(t *testing.T) {
	if got := NewCLI().name; got != "docker" {
		t.Errorf("NewCLI().name = %q, want docker", got)
	}
	if got := NewOrbctlCLI().name; got != "orbctl" {
		t.Errorf("NewOrbctlCLI().name = %q, want orbctl", got)
	}
}

func TestCLIExec_MissingBinaryNamedInError(t *testing.T) {
	ctx := context.Background()
	c := &CLI{name: "omcp-missing-binary-15"}

	if _, err := c.Exec(ctx, "status"); err == nil || !strings.Contains(err.Error(), "omcp-missing-binary-15 status") {
		t.Errorf("Exec: expected error naming the binary, got %v", err)
	}
	if _, err := c.ExecCombined(ctx, "status"); err == nil || !strings.Contains(err.Error(), "omcp-missing-binary-15 status") {
		t.Errorf("ExecCombined: expected error naming the binary, got %v", err)
	}
}
