package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

func TestHandleComposeUp_ExistingProject(t *testing.T) {
	mock := docker.NewMock()

	psOutput := `{"ID":"abc123","Names":"myproject-web-1","State":"running","Status":"Up 2 hours","Labels":"com.docker.compose.project=myproject"}`
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, psOutput, nil)
	mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
	mock.On("compose --project-directory /home/user/myproject -p myproject up -d", "Creating myproject-web-1 ... done\n", nil)

	args := composeUpArgs{
		Project: "myproject",
	}

	result, err := handleComposeUp(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "myproject") {
		t.Error("expected result to mention project name")
	}
	if !strings.Contains(result, "/home/user/myproject") {
		t.Error("expected result to mention working directory")
	}
	if !strings.Contains(result, "started") {
		t.Error("expected result to mention 'started'")
	}
}

func TestHandleComposeUp_WithServices(t *testing.T) {
	mock := docker.NewMock()

	psOutput := `{"ID":"abc123","Names":"myproject-web-1","State":"running"}`
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, psOutput, nil)
	mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
	mock.On("compose --project-directory /home/user/myproject -p myproject up -d web redis", "Creating myproject-web-1 ... done\nCreating myproject-redis-1 ... done\n", nil)

	args := composeUpArgs{
		Project:  "myproject",
		Services: []string{"web", "redis"},
	}

	result, err := handleComposeUp(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "started") {
		t.Error("expected result to indicate success")
	}
}

func TestHandleComposeDown_ExistingProject(t *testing.T) {
	mock := docker.NewMock()

	psOutput := `{"ID":"abc123","Names":"myproject-web-1","State":"running"}`
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, psOutput, nil)
	mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
	mock.On("compose --project-directory /home/user/myproject -p myproject down", "Stopping myproject-web-1 ... done\nRemoving myproject-web-1 ... done\n", nil)

	args := composeDownArgs{
		Project: "myproject",
	}

	result, err := handleComposeDown(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "stopped") {
		t.Error("expected result to mention 'stopped'")
	}
	if !strings.Contains(result, "/home/user/myproject") {
		t.Error("expected result to mention working directory")
	}
}

func TestHandleComposeDown_RemoveVolumes(t *testing.T) {
	mock := docker.NewMock()

	psOutput := `{"ID":"abc123","Names":"myproject-db-1","State":"exited"}`
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, psOutput, nil)
	mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
	mock.On("compose --project-directory /home/user/myproject -p myproject down --volumes", "Removing volume myproject_db-data ... done\n", nil)

	args := composeDownArgs{
		Project:       "myproject",
		RemoveVolumes: true,
	}

	result, err := handleComposeDown(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "stopped") {
		t.Error("expected result to mention 'stopped'")
	}
}

func TestHandleComposeUp_WorkingDir(t *testing.T) {
	mock := docker.NewMock()

	key := "compose --project-directory /home/user/myproject -p myproject up -d web"
	mock.On(key, "Creating myproject-web-1 ... done\n", nil)

	args := composeUpArgs{
		Project:    "myproject",
		WorkingDir: "/home/user/myproject",
		Services:   []string{"web"},
	}

	result, err := handleComposeUp(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "started") {
		t.Errorf("expected 'started' in result, got: %s", result)
	}
	if !strings.Contains(result, "/home/user/myproject") {
		t.Errorf("expected workdir in result, got: %s", result)
	}
	calls := mock.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected exactly 1 docker call, got %d: %v", len(calls), calls)
	}
	if got := strings.Join(calls[0], " "); got != key {
		t.Errorf("expected call %q, got %q", key, got)
	}
}

func TestHandleComposeUp_ProjectNotFound(t *testing.T) {
	mock := docker.NewMock()

	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=ghost`, "", nil)

	args := composeUpArgs{
		Project: "ghost",
	}

	_, err := handleComposeUp(context.Background(), mock, args)
	if err == nil {
		t.Fatal("expected error for non-existent project")
	}
	if !strings.Contains(err.Error(), "no containers found") {
		t.Errorf("expected 'no containers found' error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "working_dir") {
		t.Errorf("expected 'working_dir' hint in error, got: %v", err)
	}
	if !errors.Is(err, errNoProjectContainers) {
		t.Errorf("expected errors.Is(err, errNoProjectContainers), got: %v", err)
	}
}

func TestHandleComposeDown_ProjectNotFound(t *testing.T) {
	mock := docker.NewMock()

	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=ghost`, "", nil)

	args := composeDownArgs{
		Project: "ghost",
	}

	_, err := handleComposeDown(context.Background(), mock, args)
	if err == nil {
		t.Fatal("expected error for non-existent project")
	}
	if !strings.Contains(err.Error(), "no containers found") {
		t.Errorf("expected 'no containers found' error, got: %v", err)
	}
	if strings.Contains(err.Error(), "working_dir") {
		t.Errorf("expected no 'working_dir' hint in compose_down error, got: %v", err)
	}
}

func TestHandleComposeUp_DockerError(t *testing.T) {
	mock := docker.NewMock()

	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, "", fmt.Errorf("docker daemon not running"))

	args := composeUpArgs{
		Project: "myproject",
	}

	_, err := handleComposeUp(context.Background(), mock, args)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "docker daemon") {
		t.Errorf("expected docker daemon error, got: %v", err)
	}
}

func TestHandleComposeUp_EmptyProject(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleComposeUp(context.Background(), mock, composeUpArgs{Project: ""})
	assertRequiredError(t, mock, err, "project is required")
}

func TestHandleComposeDown_EmptyProject(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleComposeDown(context.Background(), mock, composeDownArgs{Project: ""})
	assertRequiredError(t, mock, err, "project is required")
}

func TestHandleComposeUp_Build(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject up -d --build"
	mock.On(key, "Building web\nContainer myproject-web-1 Started\n", nil)

	result, err := handleComposeUp(context.Background(), mock, composeUpArgs{Project: "myproject", Build: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, `Compose project "myproject" started (workdir: /home/user/myproject)`) {
		t.Errorf("expected header in result, got: %s", result)
	}
	if !strings.Contains(result, "Building web") {
		t.Errorf("expected build output in result, got: %s", result)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeUp_BuildWithServices(t *testing.T) {
	mock := docker.NewMock()
	key := "compose --project-directory /srv/app -p myproject up -d --build web"
	mock.On(key, "", nil)

	_, err := handleComposeUp(context.Background(), mock, composeUpArgs{Project: "myproject", WorkingDir: "/srv/app", Services: []string{"web"}, Build: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n := len(mock.Calls()); n != 1 {
		t.Fatalf("expected 1 call, got %d", n)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("call = %q, want %q", got, key)
	}
}

func TestHandleComposeUp_BuildFails(t *testing.T) {
	mock := docker.NewMock()
	mock.On("compose --project-directory /srv/app -p myproject up -d --build", "", fmt.Errorf("failed to solve: exit code 1"))

	_, err := handleComposeUp(context.Background(), mock, composeUpArgs{Project: "myproject", WorkingDir: "/srv/app", Build: true})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "compose up failed") || !strings.Contains(err.Error(), "failed to solve") {
		t.Errorf("unexpected error: %v", err)
	}
}
