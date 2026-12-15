package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type composeUpArgs struct {
	Project    string            `json:"project" jsonschema:"Compose project name"`
	Services   []string          `json:"services,omitempty" jsonschema:"specific services to start (default: all)"`
	WorkingDir string            `json:"working_dir,omitempty" jsonschema:"absolute path of the project directory containing the compose file. Use when the project has no containers (e.g. after compose_down). If set, the directory is not looked up from containers"`
	Build      bool              `json:"build,omitempty" jsonschema:"rebuild images before starting (docker compose up --build) (default: false)"`
	Files      []string          `json:"files,omitempty" jsonschema:"compose files passed as -f, in this order. Relative paths are taken from the working directory (default: the compose file docker compose finds in the working directory)"`
	Env        map[string]string `json:"env,omitempty" jsonschema:"environment variables (name to value) for the docker compose command itself, used for ${VAR} substitution in the compose files. Values are strings (e.g. a port as \"18080\"). Values are not echoed by this tool; do not put secrets here"`
}

type composeDownArgs struct {
	Project       string            `json:"project" jsonschema:"Compose project name"`
	RemoveVolumes bool              `json:"remove_volumes,omitempty" jsonschema:"remove named volumes declared in the volumes section (default: false)"`
	Files         []string          `json:"files,omitempty" jsonschema:"compose files passed as -f, in this order. Relative paths are taken from the working directory (default: the compose file docker compose finds in the working directory)"`
	Env           map[string]string `json:"env,omitempty" jsonschema:"environment variables (name to value) for the docker compose command itself, used for ${VAR} substitution in the compose files. Values are strings (e.g. a port as \"18080\"). Values are not echoed by this tool; do not put secrets here"`
}

// errNoProjectContainers is returned (wrapped) by discoverWorkDir when the project has no containers.
var errNoProjectContainers = errors.New("no containers found")

// composeProjectContainer holds the minimal fields we need from docker ps JSON output
// when discovering a Compose project's working directory.
type composeProjectContainer struct {
	ID string `json:"ID"`
}

// discoverWorkDir finds the working directory of a Compose project by
// inspecting one of its containers.
func discoverWorkDir(ctx context.Context, exec docker.Executor, project string) (string, error) {
	// List any container (including stopped) belonging to the project.
	psOutput, err := exec.Exec(ctx, "ps", "-a", "--format", "{{json .}}", "--filter", "label=com.docker.compose.project="+project)
	if err != nil {
		return "", fmt.Errorf("failed to list containers for project %q: %w", project, err)
	}

	psOutput = strings.TrimSpace(psOutput)
	if psOutput == "" {
		return "", fmt.Errorf("%w for project %q: cannot determine working directory", errNoProjectContainers, project)
	}

	// Parse the first container to get its ID.
	firstLine := strings.SplitN(psOutput, "\n", 2)[0]
	var c composeProjectContainer
	if err := json.Unmarshal([]byte(firstLine), &c); err != nil {
		return "", fmt.Errorf("failed to parse container JSON: %w", err)
	}

	// Inspect to find the working directory label.
	workDir, err := exec.Exec(ctx, "inspect", "--format", `{{index .Config.Labels "com.docker.compose.project.working_dir"}}`, c.ID)
	if err != nil {
		return "", fmt.Errorf("failed to inspect container %s: %w", c.ID, err)
	}

	workDir = strings.TrimSpace(workDir)
	if workDir == "" {
		return "", fmt.Errorf("container %s has no com.docker.compose.project.working_dir label", c.ID)
	}

	return workDir, nil
}

// composeEnv turns env into sorted "NAME=value" entries. Returns nil for an empty map.
func composeEnv(env map[string]string) ([]string, error) {
	if len(env) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]string, 0, len(names))
	for _, name := range names {
		if name == "" || strings.Contains(name, "=") {
			return nil, fmt.Errorf("env name %q is invalid", name)
		}
		out = append(out, name+"="+env[name])
	}
	return out, nil
}

// composeFileArgs returns "-f <path>" pairs; relative paths are joined to workDir.
func composeFileArgs(workDir string, files []string) []string {
	var out []string
	for _, f := range files {
		if !filepath.IsAbs(f) {
			f = filepath.Join(workDir, f)
		}
		out = append(out, "-f", f)
	}
	return out
}

func handleComposeUp(ctx context.Context, exec docker.Executor, args composeUpArgs) (string, error) {
	if args.Project == "" {
		return "", fmt.Errorf("project is required")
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
				return "", fmt.Errorf("%w; pass working_dir (absolute path of the directory containing the compose file) to start it", err)
			}
			return "", err
		}
	}

	cmdArgs := []string{"compose", "--project-directory", workDir, "-p", args.Project}
	cmdArgs = append(cmdArgs, composeFileArgs(workDir, args.Files)...)
	cmdArgs = append(cmdArgs, "up", "-d")
	if args.Build {
		cmdArgs = append(cmdArgs, "--build")
	}
	cmdArgs = append(cmdArgs, args.Services...)

	output, err := exec.ExecCombinedEnv(ctx, env, cmdArgs...)
	if err != nil {
		return "", fmt.Errorf("compose up failed: %w", err)
	}

	return fmt.Sprintf("Compose project %q started (workdir: %s)\n%s", args.Project, workDir, output), nil
}

func handleComposeDown(ctx context.Context, exec docker.Executor, args composeDownArgs) (string, error) {
	if args.Project == "" {
		return "", fmt.Errorf("project is required")
	}

	env, err := composeEnv(args.Env)
	if err != nil {
		return "", err
	}

	workDir, err := discoverWorkDir(ctx, exec, args.Project)
	if err != nil {
		return "", err
	}

	cmdArgs := []string{"compose", "--project-directory", workDir, "-p", args.Project}
	cmdArgs = append(cmdArgs, composeFileArgs(workDir, args.Files)...)
	cmdArgs = append(cmdArgs, "down")
	if args.RemoveVolumes {
		cmdArgs = append(cmdArgs, "--volumes")
	}

	output, err := exec.ExecCombinedEnv(ctx, env, cmdArgs...)
	if err != nil {
		return "", fmt.Errorf("compose down failed: %w", err)
	}

	return fmt.Sprintf("Compose project %q stopped (workdir: %s)\n%s", args.Project, workDir, output), nil
}

func registerComposeUpDown(server *mcp.Server, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "compose_up",
		Description: "Start a Docker Compose project with docker compose up -d (build: true adds --build to rebuild images first). The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers (pass working_dir when none remain, e.g. after compose_down). files adds -f compose files (relative paths are taken from the working directory) and env sets variables for docker compose itself (for ${VAR} in the files); pass the same files and env for the same project in compose_up, compose_down and compose_service.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args composeUpArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleComposeUp(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "compose_down",
		Description: "Stop a Docker Compose project. Discovers the project's working directory from existing containers and runs docker compose down. files adds -f compose files (relative paths are taken from the working directory) and env sets variables for docker compose itself (for ${VAR} in the files); pass the same files and env for the same project in compose_up, compose_down and compose_service.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args composeDownArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleComposeDown(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})
}
