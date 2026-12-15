package tools

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

func newComposeServiceMock() *docker.Mock {
	mock := docker.NewMock()
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, `{"ID":"abc123","Names":"myproject-web-1","State":"running","Status":"Up 2 hours","Labels":"com.docker.compose.project=myproject"}`, nil)
	mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
	return mock
}

func lastCall(mock *docker.Mock) string {
	calls := mock.Calls()
	if len(calls) == 0 {
		return ""
	}
	return strings.Join(calls[len(calls)-1], " ")
}

func TestHandleComposeService_Up(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject up -d --no-deps web"
	mock.On(key, "Container myproject-web-1 Started\n", nil)

	result, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "up"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{`Compose service "web" in project "myproject": up done (workdir: /home/user/myproject)`, "Container myproject-web-1 Started"} {
		if !strings.Contains(result, want) {
			t.Errorf("expected %q in result, got:\n%s", want, result)
		}
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeService_Stop(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject stop web"
	mock.On(key, "Container myproject-web-1 Stopped\n", nil)

	result, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "stop"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "stop done") {
		t.Errorf("expected 'stop done', got:\n%s", result)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeService_Restart(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject restart --no-deps web"
	mock.On(key, "Container myproject-web-1 Started\n", nil)

	result, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "restart"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "restart done") {
		t.Errorf("expected 'restart done', got:\n%s", result)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeService_WorkingDir(t *testing.T) {
	mock := docker.NewMock()
	mock.On("compose --project-directory /srv/app -p myproject up -d --no-deps web", "", nil)

	_, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "up", WorkingDir: "/srv/app"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mock.Calls()) != 1 {
		t.Errorf("expected exactly 1 call, got %v", mock.Calls())
	}
}

func TestHandleComposeService_Validation(t *testing.T) {
	cases := []struct {
		args composeServiceArgs
		want string
	}{
		{composeServiceArgs{Service: "web", Action: "up"}, "project is required"},
		{composeServiceArgs{Project: "myproject", Action: "up"}, "service is required"},
		{composeServiceArgs{Project: "myproject", Service: "web"}, "action is required"},
		{composeServiceArgs{Project: "myproject", Service: "web", Action: "down"}, `unknown action "down"`},
		{composeServiceArgs{Project: "myproject", Service: "web", Action: "Up"}, `unknown action "Up"`},
	}
	for _, c := range cases {
		mock := docker.NewMock()
		_, err := handleComposeService(context.Background(), mock, c.args)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: expected error containing %q, got %v", c.args, c.want, err)
		}
		if len(mock.Calls()) != 0 {
			t.Errorf("%+v: expected no calls, got %v", c.args, mock.Calls())
		}
	}
}

func TestHandleComposeService_NoContainers(t *testing.T) {
	mock := docker.NewMock()
	mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=ghost`, "", nil)

	_, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "ghost", Service: "web", Action: "up"})
	if err == nil || !strings.Contains(err.Error(), "no containers found") || !strings.Contains(err.Error(), "pass working_dir") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleComposeService_ComposeFails(t *testing.T) {
	mock := newComposeServiceMock()
	mock.On("compose --project-directory /home/user/myproject -p myproject stop web", "", fmt.Errorf("boom"))

	_, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "stop"})
	if err == nil || !strings.Contains(err.Error(), "compose stop failed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHandleComposeService_UpBuild(t *testing.T) {
	mock := newComposeServiceMock()
	key := "compose --project-directory /home/user/myproject -p myproject up -d --no-deps --build web"
	mock.On(key, "Container myproject-web-1 Started\n", nil)

	result, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: "up", Build: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "up done (workdir: /home/user/myproject)") {
		t.Errorf("unexpected result: %s", result)
	}
	if got := lastCall(mock); got != key {
		t.Errorf("last call = %q, want %q", got, key)
	}
}

func TestHandleComposeService_BuildIgnoredForStopRestart(t *testing.T) {
	tests := []struct {
		action string
		key    string
	}{
		{"stop", "compose --project-directory /srv/app -p myproject stop web"},
		{"restart", "compose --project-directory /srv/app -p myproject restart --no-deps web"},
	}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			mock := docker.NewMock()
			mock.On(tt.key, "", nil)

			_, err := handleComposeService(context.Background(), mock, composeServiceArgs{Project: "myproject", Service: "web", Action: tt.action, WorkingDir: "/srv/app", Build: true})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := lastCall(mock); got != tt.key {
				t.Errorf("last call = %q, want %q", got, tt.key)
			}
		})
	}
}

func TestHandleComposeService_FilesEnv(t *testing.T) {
	tests := []struct {
		action string
		build  bool
		key    string
	}{
		{"up", true, "compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml up -d --no-deps --build app"},
		{"stop", false, "compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml stop app"},
		{"restart", false, "compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml restart --no-deps app"},
	}
	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			mock := docker.NewMock()
			mock.On(tt.key, "", nil)
			if _, err := handleComposeService(context.Background(), mock, composeServiceArgs{
				Project:    "acct-a1",
				Service:    "app",
				Action:     tt.action,
				WorkingDir: "/srv/app",
				Build:      tt.build,
				Files:      []string{"compose.account.yaml"},
				Env:        map[string]string{"APP_ACCT": "a1"},
			}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := lastCall(mock); got != tt.key {
				t.Errorf("last call = %q, want %q", got, tt.key)
			}
			if want := []string{"APP_ACCT=a1"}; !reflect.DeepEqual(mock.Envs()[0], want) {
				t.Errorf("env = %#v, want %#v", mock.Envs()[0], want)
			}
		})
	}
}

func TestHandleComposeService_InvalidEnvName(t *testing.T) {
	mock := docker.NewMock()
	_, err := handleComposeService(context.Background(), mock, composeServiceArgs{
		Project: "acct-a1",
		Service: "app",
		Action:  "stop",
		Env:     map[string]string{"A=B": "x"},
	})
	if err == nil || !strings.Contains(err.Error(), `env name "A=B" is invalid`) {
		t.Fatalf("err = %v, want env name error", err)
	}
	if len(mock.Calls()) != 0 {
		t.Errorf("calls = %d, want 0", len(mock.Calls()))
	}
}
