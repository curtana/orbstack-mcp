package tools

import (
	"context"
	"errors"
	"fmt"
	"reflect"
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

func TestComposeEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    []string
		wantErr string
	}{
		{"nil", nil, nil, ""},
		{"sorted", map[string]string{"B": "2", "A": "1"}, []string{"A=1", "B=2"}, ""},
		{"empty name", map[string]string{"": "x"}, nil, `env name "" is invalid`},
		{"name with =", map[string]string{"A=B": "x"}, nil, `env name "A=B" is invalid`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := composeEnv(tt.env)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestComposeFileArgs(t *testing.T) {
	if got := composeFileArgs("/srv/app", nil); got != nil {
		t.Errorf("nil files: got %#v, want nil", got)
	}
	got := composeFileArgs("/srv/app", []string{"compose.account.yaml", "/abs/other.yaml", "sub/x.yaml"})
	want := []string{"-f", "/srv/app/compose.account.yaml", "-f", "/abs/other.yaml", "-f", "/srv/app/sub/x.yaml"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestHandleComposeUp_FilesEnv(t *testing.T) {
	mock := docker.NewMock()
	mock.On("compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml up -d --build", "Container acct-a1-app-1 Started\n", nil)

	result, err := handleComposeUp(context.Background(), mock, composeUpArgs{
		Project:    "acct-a1",
		WorkingDir: "/srv/app",
		Files:      []string{"compose.account.yaml"},
		Env:        map[string]string{"APP_ACCT": "a1", "APP_ACCT_PORT": "18080"},
		Build:      true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.Calls()) != 1 {
		t.Errorf("calls = %d, want 1", len(mock.Calls()))
	}
	if want := []string{"APP_ACCT=a1", "APP_ACCT_PORT=18080"}; !reflect.DeepEqual(mock.Envs()[0], want) {
		t.Errorf("env = %#v, want %#v", mock.Envs()[0], want)
	}
	if !strings.Contains(result, `Compose project "acct-a1" started (workdir: /srv/app)`) {
		t.Errorf("unexpected result: %s", result)
	}
	if strings.Contains(result, "18080") {
		t.Errorf("result must not contain env values: %s", result)
	}
}

func TestHandleComposeUp_FilesDiscovered(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject -f /home/user/myproject/a.yaml -f /home/user/myproject/b.yaml up -d web"
	mock.On(key, "", nil)

	if _, err := handleComposeUp(context.Background(), mock, composeUpArgs{
		Project:  "myproject",
		Files:    []string{"a.yaml", "b.yaml"},
		Services: []string{"web"},
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeUp_InvalidEnvName(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleComposeUp(context.Background(), mock, composeUpArgs{
		Project:    "acct-a1",
		WorkingDir: "/srv/app",
		Env:        map[string]string{"A=B": "x"},
	})
	if err == nil || !strings.Contains(err.Error(), `env name "A=B" is invalid`) {
		t.Fatalf("err = %v, want env name error", err)
	}
	if len(mock.Calls()) != 0 {
		t.Errorf("calls = %d, want 0", len(mock.Calls()))
	}
}

func TestHandleComposeUp_NoEnvPassesNil(t *testing.T) {
	mock := docker.NewMock()
	mock.On("compose --project-directory /srv/app -p myproject up -d", "", nil)

	if _, err := handleComposeUp(context.Background(), mock, composeUpArgs{Project: "myproject", WorkingDir: "/srv/app"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := [][]string{nil}; !reflect.DeepEqual(mock.Envs(), want) {
		t.Errorf("Envs() = %#v, want %#v", mock.Envs(), want)
	}
}

func TestHandleComposeDown_FilesEnv(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject -f /home/user/myproject/compose.account.yaml down --volumes"
	mock.On(key, "", nil)

	if _, err := handleComposeDown(context.Background(), mock, composeDownArgs{
		Project:       "myproject",
		RemoveVolumes: true,
		Files:         []string{"compose.account.yaml"},
		Env:           map[string]string{"APP_ACCT": "a1"},
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
	envs := mock.Envs()
	if len(envs) == 0 || !reflect.DeepEqual(envs[len(envs)-1], []string{"APP_ACCT=a1"}) {
		t.Errorf("Envs() = %#v, want last [APP_ACCT=a1]", envs)
	}
}

func TestHandleComposeDown_InvalidEnvName(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleComposeDown(context.Background(), mock, composeDownArgs{
		Project: "myproject",
		Env:     map[string]string{"": "x"},
	})
	if err == nil || !strings.Contains(err.Error(), `env name "" is invalid`) {
		t.Fatalf("err = %v, want env name error", err)
	}
	if len(mock.Calls()) != 0 {
		t.Errorf("calls = %d, want 0", len(mock.Calls()))
	}
}
