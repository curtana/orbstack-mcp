package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type composeServiceArgs struct {
	Project    string            `json:"project" jsonschema:"Compose project name"`
	Service    string            `json:"service" jsonschema:"name of the one Compose service to change (other services are not changed)"`
	Action     string            `json:"action" jsonschema:"what to do with the service: up, stop or restart"`
	WorkingDir string            `json:"working_dir,omitempty" jsonschema:"absolute path of the project directory containing the compose file. Use when the project has no containers. If set, the directory is not looked up from containers"`
	Build      bool              `json:"build,omitempty" jsonschema:"rebuild the service's image before starting (--build). Only used with action up; ignored for stop and restart (default: false)"`
	Files      []string          `json:"files,omitempty" jsonschema:"compose files passed as -f, in this order. Relative paths are taken from the working directory (default: the compose file docker compose finds in the working directory)"`
	Env        map[string]string `json:"env,omitempty" jsonschema:"environment variables (name to value) for the docker compose command itself, used for ${VAR} substitution in the compose files. Values are strings (e.g. a port as \"18080\"). Values are not echoed by this tool; do not put secrets here"`
}

func handleComposeService(ctx context.Context, exec docker.Executor, args composeServiceArgs) (string, error) {
	if args.Project == "" {
		return "", fmt.Errorf("project is required")
	}
	if args.Service == "" {
		return "", fmt.Errorf("service is required")
	}
	if args.Action == "" {
		return "", fmt.Errorf("action is required (up, stop or restart)")
	}

	var actionArgs []string
	switch args.Action {
	case "up":
		actionArgs = []string{"up", "-d", "--no-deps"}
		if args.Build {
			actionArgs = append(actionArgs, "--build")
		}
		actionArgs = append(actionArgs, args.Service)
	case "stop":
		actionArgs = []string{"stop", args.Service}
	case "restart":
		actionArgs = []string{"restart", "--no-deps", args.Service}
	default:
		return "", fmt.Errorf("unknown action %q: must be up, stop or restart", args.Action)
	}

	env, err := composeEnv(args.Env)
	if err != nil {
		return "", err
	}

	workDir := args.WorkingDir
	if workDir == "" {
		workDir, err = discoverWorkDir(ctx, exec, args.Project)
		if err != nil {
			if errors.Is(err, errNoProjectContainers) {
				return "", fmt.Errorf("%w; pass working_dir (absolute path of the directory containing the compose file)", err)
			}
			return "", err
		}
	}

	cmdArgs := []string{"compose", "--project-directory", workDir, "-p", args.Project}
	cmdArgs = append(cmdArgs, composeFileArgs(workDir, args.Files)...)
	cmdArgs = append(cmdArgs, actionArgs...)

	output, err := exec.ExecCombinedEnv(ctx, env, cmdArgs...)
	if err != nil {
		return "", fmt.Errorf("compose %s failed: %w", args.Action, err)
	}

	return fmt.Sprintf("Compose service %q in project %q: %s done (workdir: %s)\n%s", args.Service, args.Project, args.Action, workDir, output), nil
}

func registerComposeService(server *mcp.Server, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "compose_service",
		Description: "Run up, stop or restart on one service of a Docker Compose project. Only the given service is changed (up and restart use --no-deps). With action up, build: true adds --build to rebuild the service's image first. The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers. up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up. files adds -f compose files (relative paths are taken from the working directory) and env sets variables for docker compose itself (for ${VAR} in the files); pass the same files and env for the same project in compose_up, compose_down and compose_service.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args composeServiceArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleComposeService(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})
}
