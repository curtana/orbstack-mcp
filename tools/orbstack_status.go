package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type orbstackStatusArgs struct{}

func handleOrbstackStatus(ctx context.Context, orb, exec docker.Executor, args orbstackStatusArgs) (string, error) {
	status, err := orb.ExecCombined(ctx, "status")
	if err != nil {
		return "", fmt.Errorf("orbctl status failed: %w", err)
	}

	version, err := orb.Exec(ctx, "version")
	if err != nil {
		return "", fmt.Errorf("orbctl version failed: %w", err)
	}

	machines, err := orb.Exec(ctx, "list")
	if err != nil {
		return "", fmt.Errorf("orbctl list failed: %w", err)
	}
	machines = strings.TrimSpace(machines)
	if machines == "" {
		machines = "No machines."
	}

	df, err := exec.Exec(ctx, "system", "df")
	if err != nil {
		return "", fmt.Errorf("docker system df failed: %w", err)
	}

	return fmt.Sprintf("Status: %s\n\nVersion:\n%s\n\nMachines:\n%s\n\nDocker disk usage:\n%s\n",
		strings.TrimSpace(status), strings.TrimSpace(version), machines, strings.TrimSpace(df)), nil
}

func registerOrbstackStatus(server *mcp.Server, orb, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "orbstack_status",
		Description: "Show OrbStack status (orbctl status), OrbStack version, Linux machines (orbctl list) and Docker disk usage (docker system df). Read-only. Fails with the orbctl status output (e.g. Stopped) if OrbStack is not running, and fails if orbctl is not installed.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args orbstackStatusArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleOrbstackStatus(ctx, orb, exec, args)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
				IsError: true,
			}, nil, nil
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})
}
