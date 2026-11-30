package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

const testSystemDF = "TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          16        16        10.52GB   0B (0%)\n"

func newOrbstackStatusMocks(list string) (*docker.Mock, *docker.Mock) {
	orb := docker.NewMock()
	dk := docker.NewMock()
	orb.On("status", "Running\n", nil)
	orb.On("version", "Version: 2.2.5 (2020500)\nCommit: abc123 (v2.2.5)\n", nil)
	orb.On("list", list, nil)
	dk.On("system df", testSystemDF, nil)
	return orb, dk
}

func TestHandleOrbstackStatus_Running(t *testing.T) {
	orb, dk := newOrbstackStatusMocks("")

	result, err := handleOrbstackStatus(context.Background(), orb, dk, orbstackStatusArgs{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	prev := -1
	for _, want := range []string{"Status: Running", "Version: 2.2.5", "No machines.", "Docker disk usage:", "Images"} {
		i := strings.Index(result, want)
		if i < 0 {
			t.Fatalf("expected %q in result, got:\n%s", want, result)
		}
		if i <= prev {
			t.Errorf("expected %q after previous part, got:\n%s", want, result)
		}
		prev = i
	}
}

func TestHandleOrbstackStatus_WithMachines(t *testing.T) {
	orb, dk := newOrbstackStatusMocks("ubuntu  running  ubuntu  noble  arm64\n")

	result, err := handleOrbstackStatus(context.Background(), orb, dk, orbstackStatusArgs{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "ubuntu  running") {
		t.Errorf("expected machine list, got:\n%s", result)
	}
	if strings.Contains(result, "No machines.") {
		t.Errorf("did not expect 'No machines.', got:\n%s", result)
	}
}

func TestHandleOrbstackStatus_Stopped(t *testing.T) {
	orb := docker.NewMock()
	dk := docker.NewMock()
	orb.On("status", "", fmt.Errorf("orbctl status: exit status 1: Stopped\n"))

	_, err := handleOrbstackStatus(context.Background(), orb, dk, orbstackStatusArgs{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "orbctl status failed") || !strings.Contains(err.Error(), "Stopped") {
		t.Errorf("unexpected error: %v", err)
	}
	if len(orb.Calls()) != 1 {
		t.Errorf("expected 1 orbctl call, got %v", orb.Calls())
	}
	if len(dk.Calls()) != 0 {
		t.Errorf("expected no docker calls, got %v", dk.Calls())
	}
}

func TestHandleOrbstackStatus_VersionFails(t *testing.T) {
	orb := docker.NewMock()
	dk := docker.NewMock()
	orb.On("status", "Running\n", nil)
	orb.On("version", "", fmt.Errorf("boom"))

	_, err := handleOrbstackStatus(context.Background(), orb, dk, orbstackStatusArgs{})
	if err == nil || !strings.Contains(err.Error(), "orbctl version failed") {
		t.Fatalf("expected orbctl version failed error, got %v", err)
	}
	if len(orb.Calls()) != 2 {
		t.Errorf("expected 2 orbctl calls, got %v", orb.Calls())
	}
	if len(dk.Calls()) != 0 {
		t.Errorf("expected no docker calls, got %v", dk.Calls())
	}
}

func TestHandleOrbstackStatus_DiskUsageFails(t *testing.T) {
	orb, _ := newOrbstackStatusMocks("")
	dk := docker.NewMock()
	dk.On("system df", "", fmt.Errorf("boom"))

	_, err := handleOrbstackStatus(context.Background(), orb, dk, orbstackStatusArgs{})
	if err == nil || !strings.Contains(err.Error(), "docker system df failed") {
		t.Fatalf("expected docker system df failed error, got %v", err)
	}
}
