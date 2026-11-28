package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

func TestHandleRestartService_BasicRestart(t *testing.T) {
	mock := docker.NewMock()

	mock.On("restart --time 10 mycontainer", "mycontainer\n", nil)

	result, err := handleRestartService(context.Background(), mock, restartServiceArgs{
		Container: "mycontainer",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Successfully restarted container mycontainer") {
		t.Errorf("expected success message, got: %s", result)
	}
}

func TestHandleRestartService_WithCustomTimeout(t *testing.T) {
	mock := docker.NewMock()

	mock.On("restart --time 30 mycontainer", "mycontainer\n", nil)

	result, err := handleRestartService(context.Background(), mock, restartServiceArgs{
		Container: "mycontainer",
		Timeout:   30,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Successfully restarted container mycontainer") {
		t.Errorf("expected success message, got: %s", result)
	}
}

func TestHandleRestartService_ContainerNotFound(t *testing.T) {
	mock := docker.NewMock()

	mock.On("restart --time 10 nosuchcontainer", "", fmt.Errorf("Error: No such container: nosuchcontainer"))

	_, err := handleRestartService(context.Background(), mock, restartServiceArgs{
		Container: "nosuchcontainer",
	})

	if err == nil {
		t.Fatal("expected error for missing container, got nil")
	}
	if !strings.Contains(err.Error(), "restart failed") {
		t.Errorf("expected 'restart failed' error, got: %v", err)
	}
}

// assertRequiredError checks that a handler rejected an empty required arg
// with the expected message and did not call docker.
func assertRequiredError(t *testing.T, mock *docker.Mock, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("expected error containing %q, got: %v", want, err)
	}
	if n := len(mock.Calls()); n != 0 {
		t.Errorf("expected no docker calls, got %d: %v", n, mock.Calls())
	}
}

func TestHandleRestartService_EmptyContainer(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleRestartService(context.Background(), mock, restartServiceArgs{Container: ""})
	assertRequiredError(t, mock, err, "container name or ID is required")
}
