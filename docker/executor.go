package docker

import "context"

// Result is what ExecResult returns.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Executor abstracts docker CLI execution for testability.
type Executor interface {
	// Exec runs "<binary> <args>" and returns stdout.
	// Returns error (wrapping stderr) on non-zero exit.
	Exec(ctx context.Context, args ...string) (string, error)

	// ExecCombined runs "<binary> <args>" and returns combined stdout+stderr.
	// Useful for "docker logs" which outputs to both streams.
	ExecCombined(ctx context.Context, args ...string) (string, error)

	// ExecResult runs "<binary> <args>" and returns stdout, stderr and the exit code.
	// A non-zero exit is not an error. err is set (ExitCode -1) only when the binary
	// could not be run or ctx ended first; output read so far is still returned.
	ExecResult(ctx context.Context, args ...string) (Result, error)
}
