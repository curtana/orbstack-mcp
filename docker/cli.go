package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// CLI implements Executor by running a command-line binary (docker or orbctl).
type CLI struct {
	name string
}

// NewCLI returns an Executor that runs the docker binary.
func NewCLI() *CLI { return &CLI{name: "docker"} }

// NewOrbctlCLI returns an Executor that runs the orbctl binary (OrbStack).
func NewOrbctlCLI() *CLI { return &CLI{name: "orbctl"} }

func (c *CLI) Exec(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, c.name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", c.name, args[0], err, stderr.String())
	}
	return stdout.String(), nil
}

func (c *CLI) ExecCombined(ctx context.Context, args ...string) (string, error) {
	return c.ExecCombinedEnv(ctx, nil, args...)
}

func (c *CLI) ExecCombinedEnv(ctx context.Context, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, c.name, args...)
	cmd.Env = append(os.Environ(), env...)
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", c.name, args[0], err, combined.String())
	}
	return combined.String(), nil
}

func (c *CLI) ExecResult(ctx context.Context, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, c.name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if err == nil {
		return res, nil
	}
	res.ExitCode = -1
	if ctxErr := ctx.Err(); ctxErr != nil {
		return res, fmt.Errorf("%s %s: %w", c.name, args[0], ctxErr)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, fmt.Errorf("%s %s: %w", c.name, args[0], err)
}
