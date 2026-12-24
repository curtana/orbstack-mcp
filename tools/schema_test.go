package tools

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

func connectTestClient(t *testing.T, mock *docker.Mock) *mcp.ClientSession {
	t.Helper()
	return connectTestClientWithOrb(t, mock, docker.NewMock())
}

func connectTestClientWithOrb(t *testing.T, mock, orb *docker.Mock) *mcp.ClientSession {
	t.Helper()
	return connectTestClientVersion(t, mock, orb, "")
}

// connectTestClientVersion connects an in-memory client that requests the given
// protocol version ("" = SDK default, which is 2026-07-28 in v1.8.0).
func connectTestClientVersion(t *testing.T, mock, orb *docker.Mock, version string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	RegisterAll(server, mock, orb)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientTransport, &mcp.ClientSessionOptions{ProtocolVersion: version})
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func TestToolsList_Required(t *testing.T) {
	want := map[string][]string{
		"list_containers":   nil,
		"get_logs":          {"container"},
		"search_logs":       {"container", "pattern"},
		"compose_logs":      {"project"},
		"container_exec":    {"container", "command"},
		"restart_service":   {"container"},
		"container_stats":   nil,
		"container_inspect": {"container"},
		"container_health":  {"container"},
		"log_diff":          {"container", "period1_start", "period1_end", "period2_start", "period2_end"},
		"compose_up":        {"project"},
		"compose_down":      {"project"},
		"container_events":  nil,
		"orbstack_status":   nil,
		"container_start":   {"container"},
		"container_stop":    {"container"},
		"compose_service":   {"project", "service", "action"},
		"container_run":     {"image"},
		"list_images":       nil,
		"list_networks":     nil,
		"list_volumes":      nil,
	}

	session := connectTestClient(t, docker.NewMock())
	res, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(res.Tools) != len(want) {
		t.Errorf("expected %d tools, got %d", len(want), len(res.Tools))
	}

	for _, tool := range res.Tools {
		expected, ok := want[tool.Name]
		if !ok {
			t.Errorf("unexpected tool %q", tool.Name)
			continue
		}
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatalf("marshal schema of %s: %v", tool.Name, err)
		}
		var schema struct {
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("unmarshal schema of %s: %v", tool.Name, err)
		}
		got := append([]string(nil), schema.Required...)
		exp := append([]string(nil), expected...)
		sort.Strings(got)
		sort.Strings(exp)
		if len(got) != len(exp) {
			t.Errorf("%s: required = %v, want %v", tool.Name, got, exp)
			continue
		}
		for i := range got {
			if got[i] != exp[i] {
				t.Errorf("%s: required = %v, want %v", tool.Name, got, exp)
				break
			}
		}
	}
}

func TestCallTool_OptionalArgsOmitted(t *testing.T) {
	mock := docker.NewMock()
	mock.On("stats --no-stream --format {{json .}}", `{"Container":"abc123","Name":"nginx","ID":"abc123def456","CPUPerc":"0.50%","MemUsage":"50MiB / 1GiB","MemPerc":"5.00%","NetIO":"1.2kB / 3.4kB","BlockIO":"10MB / 20MB","PIDs":"5"}`, nil)
	mock.On("inspect mycontainer", inspectJSON, nil)

	session := connectTestClient(t, mock)

	cases := []struct {
		name string
		args map[string]any
	}{
		{"container_stats", map[string]any{}},
		{"container_inspect", map[string]any{"container": "mycontainer"}},
	}
	for _, c := range cases {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.name, Arguments: c.args})
		if err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
			continue
		}
		if res.IsError {
			t.Errorf("%s: unexpected IsError result: %+v", c.name, res.Content)
		}
	}
}

func TestCallTool_OrbstackStatus(t *testing.T) {
	orb, dk := newOrbstackStatusMocks("")
	session := connectTestClientWithOrb(t, dk, orb)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "orbstack_status", Arguments: map[string]any{}})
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
	if !strings.Contains(text.Text, "Status: Running") {
		t.Errorf("expected 'Status: Running', got:\n%s", text.Text)
	}
}

func TestCallTool_MissingRequiredKeyIsError(t *testing.T) {
	mock := docker.NewMock()
	session := connectTestClient(t, mock)

	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"get_logs", map[string]any{}, `missing properties: ["container"]`},
		{"compose_service", map[string]any{"project": "p", "service": "s"}, `missing properties: ["action"]`},
		{"container_inspect", map[string]any{"container": "x", "show_env_values": "true"}, `validating "arguments"`},
	}
	for _, c := range cases {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.name, Arguments: c.args})
		if err != nil {
			t.Errorf("%s: expected IsError result, got protocol error: %v", c.name, err)
			continue
		}
		if !res.IsError {
			t.Errorf("%s: expected IsError true", c.name)
		}
		text, ok := res.Content[0].(*mcp.TextContent)
		if !ok {
			t.Errorf("%s: expected TextContent, got %T", c.name, res.Content[0])
			continue
		}
		if !strings.Contains(text.Text, c.want) {
			t.Errorf("%s: expected text to contain %q, got:\n%s", c.name, c.want, text.Text)
		}
	}
	if n := len(mock.Calls()); n != 0 {
		t.Errorf("expected no docker calls, got %d", n)
	}
}

func TestCallTool_ContainerRun(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult("run --rm --name omcp-run-abcd1234 --pull missing --network none -e A=1 alpine:3.20 echo hi", docker.Result{Stdout: "hi\n"}, nil)
	session := connectTestClient(t, mock)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "container_run", Arguments: map[string]any{
		"image":   "alpine:3.20",
		"env":     map[string]any{"A": "1"},
		"command": []any{"echo", "hi"},
	}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected IsError result: %+v", res.Content)
	}
	if text := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, "exited with code 0") {
		t.Errorf("expected 'exited with code 0', got:\n%s", text)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{Name: "container_run", Arguments: map[string]any{
		"image":  "alpine:3.20",
		"mounts": []any{map[string]any{"host": "/x"}},
	}})
	if err != nil {
		t.Fatalf("expected IsError result, got protocol error: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError true")
	}
	if text := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(text, `validating "arguments"`) {
		t.Errorf("expected validating error, got:\n%s", text)
	}
}

func TestProtocolVersions_ListTools(t *testing.T) {
	for _, version := range []string{"2025-06-18", "2025-11-25", "2026-07-28"} {
		t.Run(version, func(t *testing.T) {
			session := connectTestClientVersion(t, docker.NewMock(), docker.NewMock(), version)
			if got := session.InitializeResult().ProtocolVersion; got != version {
				t.Errorf("expected protocol version %s, got %s", version, got)
			}
			res, err := session.ListTools(context.Background(), nil)
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}
			if len(res.Tools) != 21 {
				t.Errorf("expected 21 tools, got %d", len(res.Tools))
			}
		})
	}
}

// TestCallTool_HandlerErrorIsError checks that a handler error reaches the
// client as IsError with the error text as the only TextContent.
func TestCallTool_HandlerErrorIsError(t *testing.T) {
	session := connectTestClient(t, docker.NewMock())

	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"list_containers", map[string]any{}, "failed to list containers: unexpected docker command: docker ps -a --format {{json .}}"},
		{"get_logs", map[string]any{"container": ""}, "container name or ID is required"},
		{"search_logs", map[string]any{"container": "c", "pattern": ""}, "pattern is required"},
		{"compose_logs", map[string]any{"project": ""}, "project is required"},
		{"container_exec", map[string]any{"container": "c", "command": ""}, "command is required"},
		{"restart_service", map[string]any{"container": ""}, "container name or ID is required"},
		{"container_stats", map[string]any{}, "failed to get container stats: unexpected docker command: docker stats --no-stream --format {{json .}}"},
		{"container_inspect", map[string]any{"container": ""}, "container name or ID is required"},
		{"container_health", map[string]any{"container": ""}, "container name or ID is required"},
		{"log_diff", map[string]any{"container": "c", "period1_start": "", "period1_end": "", "period2_start": "", "period2_end": ""}, "period1_start is required"},
		{"compose_up", map[string]any{"project": ""}, "project is required"},
		{"compose_down", map[string]any{"project": ""}, "project is required"},
		{"container_events", map[string]any{}, "failed to get events: unexpected docker command: docker events --filter type=container --since 1h --until 0s --format {{json .}}"},
		{"orbstack_status", map[string]any{}, "orbctl status failed: unexpected docker command: docker status"},
		{"container_start", map[string]any{"container": ""}, "container name or ID is required"},
		{"container_stop", map[string]any{"container": ""}, "container name or ID is required"},
		{"compose_service", map[string]any{"project": "p", "service": "s", "action": ""}, "action is required (up, stop or restart)"},
		{"list_images", map[string]any{}, "failed to list images: unexpected docker command: docker images -a --format {{json .}}"},
		{"list_networks", map[string]any{}, "failed to list networks: unexpected docker command: docker network ls --format {{json .}}"},
		{"list_volumes", map[string]any{}, "failed to list volumes: unexpected docker command: docker volume ls --format {{json .}}"},
	}
	for _, c := range cases {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: c.name, Arguments: c.args})
		if err != nil {
			t.Errorf("%s: expected IsError result, got protocol error: %v", c.name, err)
			continue
		}
		if !res.IsError {
			t.Errorf("%s: expected IsError true", c.name)
		}
		if res.StructuredContent != nil {
			t.Errorf("%s: expected no structured content, got %v", c.name, res.StructuredContent)
		}
		if len(res.Content) != 1 {
			t.Errorf("%s: expected 1 content, got %d", c.name, len(res.Content))
			continue
		}
		text, ok := res.Content[0].(*mcp.TextContent)
		if !ok {
			t.Errorf("%s: expected TextContent, got %T", c.name, res.Content[0])
			continue
		}
		if text.Text != c.want {
			t.Errorf("%s: text = %q, want %q", c.name, text.Text, c.want)
		}
	}
}
