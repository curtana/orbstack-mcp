package docker

import (
	"bytes"
	"context"
	"fmt"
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
	cmd := exec.CommandContext(ctx, c.name, args...)
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", c.name, args[0], err, combined.String())
	}
	return combined.String(), nil
}
