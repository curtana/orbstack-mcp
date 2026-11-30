package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

func assertSingleCall(t *testing.T, mock *docker.Mock, want string) {
	t.Helper()
	calls := mock.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected exactly 1 call, got %v", calls)
	}
	if got := strings.Join(calls[0], " "); got != want {
		t.Errorf("call = %q, want %q", got, want)
	}
}

func TestHandleContainerStart(t *testing.T) {
	mock := docker.NewMock()
	mock.On("start web", "web\n", nil)

	result, err := handleContainerStart(context.Background(), mock, containerStartStopArgs{Container: "web"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "Started container web" {
		t.Errorf("result = %q", result)
	}
	assertSingleCall(t, mock, "start web")
}

func TestHandleContainerStop(t *testing.T) {
	mock := docker.NewMock()
	mock.On("stop web", "web\n", nil)

	result, err := handleContainerStop(context.Background(), mock, containerStartStopArgs{Container: "web"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "Stopped container web" {
		t.Errorf("result = %q", result)
	}
	assertSingleCall(t, mock, "stop web")
}

func TestHandleContainerStart_Empty(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleContainerStart(context.Background(), mock, containerStartStopArgs{Container: ""})
	if err == nil || err.Error() != "container name or ID is required" {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.Calls()) != 0 {
		t.Errorf("expected no calls, got %v", mock.Calls())
	}
}

func TestHandleContainerStop_Empty(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleContainerStop(context.Background(), mock, containerStartStopArgs{Container: ""})
	if err == nil || err.Error() != "container name or ID is required" {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.Calls()) != 0 {
		t.Errorf("expected no calls, got %v", mock.Calls())
	}
}

func TestHandleContainerStart_Error(t *testing.T) {
	mock := docker.NewMock()
	mock.On("start ghost", "", fmt.Errorf("docker start: exit status 1: Error response from daemon: No such container: ghost"))

	_, err := handleContainerStart(context.Background(), mock, containerStartStopArgs{Container: "ghost"})
	if err == nil || !strings.Contains(err.Error(), "start failed") || !strings.Contains(err.Error(), "No such container: ghost") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleContainerStop_Error(t *testing.T) {
	mock := docker.NewMock()
	mock.On("stop ghost", "", fmt.Errorf("docker stop: exit status 1: Error response from daemon: No such container: ghost"))

	_, err := handleContainerStop(context.Background(), mock, containerStartStopArgs{Container: "ghost"})
	if err == nil || !strings.Contains(err.Error(), "stop failed") || !strings.Contains(err.Error(), "No such container: ghost") {
		t.Fatalf("unexpected error: %v", err)
	}
}
