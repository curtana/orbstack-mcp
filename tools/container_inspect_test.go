package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

const inspectJSON = `[{
  "Id": "abc123",
  "Config": {
    "Env": [
      "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
      "NGINX_VERSION=1.25.0",
      "MY_VAR=hello"
    ]
  },
  "HostConfig": {
    "PortBindings": {
      "80/tcp": [
        {"HostIp": "", "HostPort": "8080"}
      ],
      "443/tcp": [
        {"HostIp": "127.0.0.1", "HostPort": "8443"}
      ]
    }
  },
  "Mounts": [
    {
      "Type": "bind",
      "Source": "/host/data",
      "Destination": "/container/data",
      "RW": true
    },
    {
      "Type": "volume",
      "Source": "my-volume",
      "Destination": "/container/vol",
      "RW": false
    }
  ],
  "NetworkSettings": {
    "Ports": {
      "80/tcp": [
        {"HostIp": "0.0.0.0", "HostPort": "8080"}
      ],
      "443/tcp": [
        {"HostIp": "127.0.0.1", "HostPort": "8443"}
      ]
    },
    "Networks": {
      "bridge": {
        "IPAddress": "172.17.0.2",
        "Gateway": "172.17.0.1",
        "MacAddress": "02:42:ac:11:00:02"
      }
    }
  }
}]`

func TestHandleContainerInspect_AllSection(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "all"}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should contain pretty-printed JSON
	if !strings.Contains(result, "abc123") {
		t.Errorf("expected full inspect output to contain container ID, got:\n%s", result)
	}
	for _, want := range []string{"NGINX_VERSION=***", `"MY_VAR=***"`, "/host/data"} {
		if !strings.Contains(result, want) {
			t.Errorf("expected full inspect output to contain %q, got:\n%s", want, result)
		}
	}
	for _, leak := range []string{"1.25.0", "hello", "/usr/local/sbin"} {
		if strings.Contains(result, leak) {
			t.Errorf("expected env value %q to be masked, got:\n%s", leak, result)
		}
	}
}

func TestHandleContainerInspect_AllSectionShowValues(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "all", ShowEnvValues: true}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, want := range []string{"NGINX_VERSION=1.25.0", "MY_VAR=hello"} {
		if !strings.Contains(result, want) {
			t.Errorf("expected full inspect output to contain %q, got:\n%s", want, result)
		}
	}
}

func TestHandleContainerInspect_EnvSection(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "env"}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Environment Variables:") {
		t.Errorf("expected 'Environment Variables:' header, got:\n%s", result)
	}
	for _, want := range []string{"NGINX_VERSION=***", "MY_VAR=***", "PATH=***"} {
		if !strings.Contains(result, want) {
			t.Errorf("expected masked env var %q, got:\n%s", want, result)
		}
	}
	for _, leak := range []string{"1.25.0", "hello", "/usr/local/sbin"} {
		if strings.Contains(result, leak) {
			t.Errorf("expected env value %q to be masked, got:\n%s", leak, result)
		}
	}
}

func TestHandleContainerInspect_EnvSectionShowValues(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "env", ShowEnvValues: true}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "NGINX_VERSION=1.25.0") {
		t.Errorf("expected env var NGINX_VERSION, got:\n%s", result)
	}
	if !strings.Contains(result, "MY_VAR=hello") {
		t.Errorf("expected env var MY_VAR, got:\n%s", result)
	}
}

func TestHandleContainerInspect_PortsSection(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "ports"}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Port Bindings:") {
		t.Errorf("expected 'Port Bindings:' header, got:\n%s", result)
	}
	if !strings.Contains(result, "80/tcp") {
		t.Errorf("expected port 80/tcp, got:\n%s", result)
	}
	if !strings.Contains(result, "8080") {
		t.Errorf("expected host port 8080, got:\n%s", result)
	}
}

func TestHandleContainerInspect_VolumesSection(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	args := containerInspectArgs{Container: "mycontainer", Section: "volumes"}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Mounts:") {
		t.Errorf("expected 'Mounts:' header, got:\n%s", result)
	}
	if !strings.Contains(result, "/host/data") {
		t.Errorf("expected source path, got:\n%s", result)
	}
	if !strings.Contains(result, "/container/data") {
		t.Errorf("expected destination path, got:\n%s", result)
	}
	if !strings.Contains(result, "[bind]") {
		t.Errorf("expected mount type 'bind', got:\n%s", result)
	}
	if !strings.Contains(result, "(ro)") {
		t.Errorf("expected read-only mount indicator, got:\n%s", result)
	}
}

func TestHandleContainerInspect_DefaultSection(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)

	// Empty section should default to "all"
	args := containerInspectArgs{Container: "mycontainer", Section: ""}
	result, err := handleContainerInspect(context.Background(), mock, args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "abc123") {
		t.Errorf("expected default section (all) to contain container ID, got:\n%s", result)
	}
	if !strings.Contains(result, "MY_VAR=***") {
		t.Errorf("expected default section (all) to contain masked MY_VAR, got:\n%s", result)
	}
	if strings.Contains(result, "hello") {
		t.Errorf("expected default section (all) to mask env value, got:\n%s", result)
	}
}

func TestHandleContainerInspect_ContainerNotFound(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect nosuchcontainer", "", fmt.Errorf("Error: No such container: nosuchcontainer"))

	args := containerInspectArgs{Container: "nosuchcontainer", Section: "all"}
	_, err := handleContainerInspect(context.Background(), mock, args)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "nosuchcontainer") {
		t.Errorf("expected error to mention container name, got: %v", err)
	}
}

func TestHandleContainerInspect_EmptyContainer(t *testing.T) {
	mock := docker.NewMock()

	args := containerInspectArgs{Container: "", Section: "all"}
	_, err := handleContainerInspect(context.Background(), mock, args)
	if err == nil {
		t.Fatal("expected an error for empty container name, got nil")
	}

	if !strings.Contains(err.Error(), "required") {
		t.Errorf("expected error about required container, got: %v", err)
	}
}

func TestMaskEnvEntry(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"DB_PASSWORD=s3cret", "DB_PASSWORD=***"},
		{"EMPTY=", "EMPTY=***"},
		{"OPTS=a=b", "OPTS=***"},
		{"NOEQ", "NOEQ"},
	}
	for _, c := range cases {
		if got := maskEnvEntry(c.in); got != c.want {
			t.Errorf("maskEnvEntry(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCallTool_ContainerInspectMasksByDefault(t *testing.T) {
	mock := docker.NewMock()
	mock.On("inspect mycontainer", inspectJSON, nil)
	session := connectTestClient(t, mock)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "container_inspect",
		Arguments: map[string]any{"container": "mycontainer", "section": "env"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected IsError result: %+v", res.Content)
	}
	if len(res.Content) == 0 {
		t.Fatal("expected content, got none")
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	if !strings.Contains(text.Text, "MY_VAR=***") {
		t.Errorf("expected masked MY_VAR, got:\n%s", text.Text)
	}
	if strings.Contains(text.Text, "hello") {
		t.Errorf("expected env value to be masked, got:\n%s", text.Text)
	}
}
