package tools

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type containerStartStopArgs struct {
	Container string `json:"container" jsonschema:"container name or ID"`
}

func handleContainerStart(ctx context.Context, exec docker.Executor, args containerStartStopArgs) (string, error) {
	if args.Container == "" {
		return "", fmt.Errorf("container name or ID is required")
	}

	if _, err := exec.Exec(ctx, "start", args.Container); err != nil {
		return "", fmt.Errorf("start failed: %w", err)
	}

	return fmt.Sprintf("Started container %s", args.Container), nil
}

func handleContainerStop(ctx context.Context, exec docker.Executor, args containerStartStopArgs) (string, error) {
	if args.Container == "" {
		return "", fmt.Errorf("container name or ID is required")
	}

	if _, err := exec.Exec(ctx, "stop", args.Container); err != nil {
		return "", fmt.Errorf("stop failed: %w", err)
	}

	return fmt.Sprintf("Stopped container %s", args.Container), nil
}

func registerContainerStartStop(server *mcp.Server, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "container_start",
		Description: "Start one stopped container with docker start. Only the given container is started.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args containerStartStopArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleContainerStart(ctx, exec, args)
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

	mcp.AddTool(server, &mcp.Tool{
		Name:        "container_stop",
		Description: "Stop one running container with docker stop (docker default timeout of 10 seconds). Only the given container is stopped.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args containerStartStopArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleContainerStop(ctx, exec, args)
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
