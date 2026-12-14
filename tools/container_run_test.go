package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

const runK0 = "run --rm --name omcp-run-abcd1234 --pull missing --network none alpine:3.20"

func setRunSuffix(t *testing.T, s string) {
	t.Helper()
	orig := runSuffix
	runSuffix = func() string { return s }
	t.Cleanup(func() { runSuffix = orig })
}

func mustContain(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("expected %q in:\n%s", w, got)
		}
	}
}

func TestHandleContainerRun_WaitDefaults(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stdout: "hi\n"}, nil)

	out, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mustContain(t, out, "Container omcp-run-abcd1234 exited with code 0", "--- stdout ---\nhi\n", "--- stderr ---\n(empty)")
}

func TestHandleContainerRun_WaitAllOptions(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", "a.txt"), []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	realData, err := filepath.EvalSymlinks(filepath.Join(root, "data"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("ORBSTACK_MCP_MOUNT_ROOTS", "relative:/omcp-no-such-root-37:"+root)

	mock := docker.NewMock()
	mock.OnResult("run --rm --name omcp-verify-37-x-abcd1234 --pull never --network bridge --read-only --user 10001 -e A=1 -e B=2 --mount type=bind,source="+realData+",target=/data,readonly alpine:3.20 cat /data/a.txt", docker.Result{Stdout: "v1\n"}, nil)

	out, err := handleContainerRun(context.Background(), mock, containerRunArgs{
		Image:      "alpine:3.20",
		Command:    []string{"cat", "/data/a.txt"},
		User:       "10001",
		ReadOnly:   true,
		Network:    "bridge",
		Pull:       "never",
		NamePrefix: "omcp-verify-37-x",
		Env:        map[string]string{"B": "2", "A": "1"},
		Mounts:     []runMount{{Host: root + "/data", Container: "/data", ReadOnly: true}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mustContain(t, out, "v1")
}

func TestHandleContainerRun_NonZeroExitIsResult(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stderr: "cat: can't open\n", ExitCode: 1}, nil)

	out, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mustContain(t, out, "exited with code 1", "can't open")
}

func TestHandleContainerRun_DockerExit125IsError(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stderr: "Unable to find image\n", ExitCode: 125}, nil)

	_, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err == nil {
		t.Fatal("expected error")
	}
	mustContain(t, err.Error(), "docker exit code 125", "Unable to find image")
}

func TestHandleContainerRun_ExecFails(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{ExitCode: -1}, errors.New("docker run: exec: not found"))

	_, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err == nil {
		t.Fatal("expected error")
	}
	mustContain(t, err.Error(), "run failed", "not found")
	if n := len(mock.Calls()); n != 1 {
		t.Errorf("expected 1 call, got %d", n)
	}
}

func TestHandleContainerRun_TimeoutKills(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stdout: "partial\n", ExitCode: -1}, fmt.Errorf("docker run: %w", context.DeadlineExceeded))
	mock.On("kill omcp-run-abcd1234", "omcp-run-abcd1234\n", nil)

	_, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20", Timeout: 5})
	if err == nil {
		t.Fatal("expected error")
	}
	mustContain(t, err.Error(), "run timed out after 5 seconds", "killed container omcp-run-abcd1234 (removed by --rm)", "partial")
	calls := mock.Calls()
	if len(calls) != 2 {
		t.Fatalf("expected 2 calls, got %d", len(calls))
	}
	if got := strings.Join(calls[1], " "); got != "kill omcp-run-abcd1234" {
		t.Errorf("second call = %q, want kill omcp-run-abcd1234", got)
	}
}

func TestHandleContainerRun_CanceledKillFails(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{ExitCode: -1}, fmt.Errorf("docker run: %w", context.Canceled))
	mock.On("kill omcp-run-abcd1234", "", errors.New("docker kill: exit status 1: No such container"))

	_, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err == nil {
		t.Fatal("expected error")
	}
	mustContain(t, err.Error(), "run was canceled", "docker kill omcp-run-abcd1234 failed", "No such container")
}

func TestHandleContainerRun_DefaultTimeoutInMessage(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stdout: "partial\n", ExitCode: -1}, fmt.Errorf("docker run: %w", context.DeadlineExceeded))
	mock.On("kill omcp-run-abcd1234", "omcp-run-abcd1234\n", nil)

	_, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20", Timeout: 0})
	if err == nil {
		t.Fatal("expected error")
	}
	mustContain(t, err.Error(), "run timed out after 60 seconds")
}

func TestTruncateOutput(t *testing.T) {
	if got, want := truncateOutput(strings.Repeat("a", 20000)), strings.Repeat("a", 16384)+"\n... [truncated: showed 16384 of 20000 bytes]\n"; got != want {
		t.Errorf("20000 a's: got %d bytes ending %q", len(got), got[len(got)-50:])
	}

	got := truncateOutput(strings.Repeat("a", 16383) + "가" + "b")
	if !strings.HasPrefix(got, strings.Repeat("a", 16383)+"\n") {
		t.Error("expected the 16383 a's then the mark")
	}
	mustContain(t, got, "showed 16383 of 16387 bytes")
	if !utf8.ValidString(got) {
		t.Error("expected valid UTF-8")
	}

	same := strings.Repeat("a", 16384)
	if got := truncateOutput(same); got != same {
		t.Error("16384-byte string should be unchanged")
	}
}

func TestHandleContainerRun_TruncatesStreams(t *testing.T) {
	setRunSuffix(t, "abcd1234")
	mock := docker.NewMock()
	mock.OnResult(runK0, docker.Result{Stdout: strings.Repeat("a", 20000)}, nil)

	out, err := handleContainerRun(context.Background(), mock, containerRunArgs{Image: "alpine:3.20"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mustContain(t, out, "showed 16384 of 20000 bytes")
	if strings.Contains(out, strings.Repeat("a", 16385)) {
		t.Error("expected stdout cut to 16384 bytes")
	}
}

func TestRunSuffix_Default(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}$`)
	a, b := runSuffix(), runSuffix()
	if !re.MatchString(a) || !re.MatchString(b) {
		t.Errorf("suffixes %q, %q are not 8 hex digits", a, b)
	}
	if a == b {
		t.Errorf("two suffixes are the same: %q", a)
	}
}
