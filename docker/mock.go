package docker

import (
	"context"
	"fmt"
	"strings"
)

// Mock implements Executor for testing.
// Register expected command outputs with On().
type Mock struct {
	calls      [][]string
	envs       [][]string
	results    map[string]mockResult
	runResults map[string]mockRunResult
}

type mockResult struct {
	output string
	err    error
}

type mockRunResult struct {
	res Result
	err error
}

func NewMock() *Mock {
	return &Mock{
		results:    make(map[string]mockResult),
		runResults: make(map[string]mockRunResult),
	}
}

// On registers a response for a specific docker command.
// The key is the joined args (e.g., "ps --format {{json .}}").
func (m *Mock) On(args string, output string, err error) {
	m.results[args] = mockResult{output: output, err: err}
}

// OnResult registers a response for ExecResult. The key is the joined args.
func (m *Mock) OnResult(args string, res Result, err error) {
	m.runResults[args] = mockRunResult{res: res, err: err}
}

// Calls returns all recorded invocations.
func (m *Mock) Calls() [][]string {
	return m.calls
}

func (m *Mock) Exec(ctx context.Context, args ...string) (string, error) {
	return m.exec(args)
}

func (m *Mock) ExecCombined(ctx context.Context, args ...string) (string, error) {
	return m.exec(args)
}

// ExecCombinedEnv answers like ExecCombined (same On keys) and records env.
func (m *Mock) ExecCombinedEnv(ctx context.Context, env []string, args ...string) (string, error) {
	m.envs = append(m.envs, env)
	return m.exec(args)
}

// Envs returns the env each ExecCombinedEnv call got, in order.
func (m *Mock) Envs() [][]string {
	return m.envs
}

func (m *Mock) exec(args []string) (string, error) {
	m.calls = append(m.calls, args)
	key := strings.Join(args, " ")
	if r, ok := m.results[key]; ok {
		return r.output, r.err
	}
	return "", fmt.Errorf("unexpected docker command: docker %s", key)
}

// ExecResult records the call like Exec; an unregistered key returns
// Result{ExitCode: -1} and "unexpected docker command: docker <key>".
func (m *Mock) ExecResult(ctx context.Context, args ...string) (Result, error) {
	m.calls = append(m.calls, args)
	key := strings.Join(args, " ")
	if r, ok := m.runResults[key]; ok {
		return r.res, r.err
	}
	return Result{ExitCode: -1}, fmt.Errorf("unexpected docker command: docker %s", key)
}
