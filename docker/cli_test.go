package docker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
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
	_, err := c.ExecCombinedEnv(ctx, []string{"A=b"}, "status")
	if err == nil || !strings.Contains(err.Error(), "omcp-missing-binary-15 status") {
		t.Errorf("ExecCombinedEnv: expected error naming the binary, got %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "A=b") {
		t.Errorf("ExecCombinedEnv: error must not contain env, got %v", err)
	}
}

func TestCLIExecCombinedEnv_AddsToEnviron(t *testing.T) {
	t.Setenv("OMCP_TEST_INHERITED", "kept")
	c := &CLI{name: "sh"}
	out, err := c.ExecCombinedEnv(context.Background(), []string{"OMCP_TEST_ADDED=added"}, "-c", "echo $OMCP_TEST_INHERITED $OMCP_TEST_ADDED")
	if err != nil {
		t.Fatal(err)
	}
	if out != "kept added\n" {
		t.Errorf("out = %q, want %q", out, "kept added\n")
	}
}

func TestCLIExecCombinedEnv_Overrides(t *testing.T) {
	t.Setenv("OMCP_TEST_OVER", "old")
	c := &CLI{name: "sh"}
	out, err := c.ExecCombinedEnv(context.Background(), []string{"OMCP_TEST_OVER=new"}, "-c", "echo $OMCP_TEST_OVER")
	if err != nil {
		t.Fatal(err)
	}
	if out != "new\n" {
		t.Errorf("out = %q, want %q", out, "new\n")
	}
}

func TestCLIExecCombined_InheritsEnviron(t *testing.T) {
	t.Setenv("OMCP_TEST_INHERITED", "kept")
	c := &CLI{name: "sh"}
	out, err := c.ExecCombined(context.Background(), "-c", "echo $OMCP_TEST_INHERITED")
	if err != nil {
		t.Fatal(err)
	}
	if out != "kept\n" {
		t.Errorf("out = %q, want %q", out, "kept\n")
	}
}

func TestCLIExecResult_StreamsAndExitCode(t *testing.T) {
	c := &CLI{name: "sh"}
	res, err := c.ExecResult(context.Background(), "-c", "echo out; echo err >&2; exit 3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Stdout != "out\n" || res.Stderr != "err\n" || res.ExitCode != 3 {
		t.Errorf("got %+v, want stdout %q, stderr %q, exit 3", res, "out\n", "err\n")
	}
}

func TestCLIExecResult_ContextDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	c := &CLI{name: "sh"}
	start := time.Now()
	res, err := c.ExecResult(ctx, "-c", "echo started; exec sleep 5")
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("took %v, want well under 5s", elapsed)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got %v", err)
	}
	if res.ExitCode != -1 {
		t.Errorf("ExitCode = %d, want -1", res.ExitCode)
	}
	if res.Stdout != "started\n" {
		t.Errorf("Stdout = %q, want %q", res.Stdout, "started\n")
	}
}

func TestCLIExecResult_MissingBinary(t *testing.T) {
	c := &CLI{name: "omcp-missing-binary-37"}
	res, err := c.ExecResult(context.Background(), "run")
	if err == nil || !strings.Contains(err.Error(), "omcp-missing-binary-37 run") {
		t.Errorf("expected error naming the binary, got %v", err)
	}
	if res.ExitCode != -1 {
		t.Errorf("ExitCode = %d, want -1", res.ExitCode)
	}
}

func TestMockExecResult(t *testing.T) {
	ctx := context.Background()
	m := NewMock()
	want := Result{Stdout: "o", Stderr: "e", ExitCode: 2}
	m.OnResult("run x", want, nil)

	got, err := m.ExecResult(ctx, "run", "x")
	if err != nil || got != want {
		t.Errorf("ExecResult = %+v, %v; want %+v, nil", got, err, want)
	}
	calls := m.Calls()
	if len(calls) != 1 || strings.Join(calls[0], " ") != "run x" {
		t.Errorf("Calls = %v, want [[run x]]", calls)
	}
	if _, err := m.ExecResult(ctx, "other"); err == nil || !strings.Contains(err.Error(), "unexpected docker command: docker other") {
		t.Errorf("expected unexpected command error, got %v", err)
	}
	m.On("a", "x", nil)
	if _, err := m.ExecResult(ctx, "a"); err == nil {
		t.Error("expected On key not to be found by ExecResult")
	}
}
