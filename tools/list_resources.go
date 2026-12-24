package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type listImagesArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only images with a repository:tag containing this text (case-sensitive; <none> matches untagged images)"`
}

type listNetworksArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only networks whose name contains this text (case-sensitive)"`
}

type listVolumesArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only volumes whose name contains this text (case-sensitive)"`
}

type imageInfo struct {
	ID         string `json:"ID"`
	Repository string `json:"Repository"`
	Tag        string `json:"Tag"`
	Size       string `json:"Size"`
	CreatedAt  string `json:"CreatedAt"`
	Containers string `json:"Containers"`
}

// namedResource is the part of docker network ls / volume ls JSON we use.
type namedResource struct {
	Name string `json:"Name"`
}

// parseJSONLines decodes docker's one-object-per-line JSON output, skipping blank lines.
func parseJSONLines[T any](output string) ([]T, error) {
	var items []T
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var item T
		if err := json.Unmarshal([]byte(line), &item); err != nil {
			return nil, fmt.Errorf("failed to parse docker JSON: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}

// noneFound is the result text when there is nothing to list.
func noneFound(kind, name string) string {
	if name != "" {
		return fmt.Sprintf("No %ss found matching %q.", kind, name)
	}
	return fmt.Sprintf("No %ss found.", kind)
}

func handleListImages(ctx context.Context, exec docker.Executor, args listImagesArgs) (string, error) {
	output, err := exec.Exec(ctx, "images", "-a", "--format", "{{json .}}")
	if err != nil {
		return "", fmt.Errorf("failed to list images: %w", err)
	}
	images, err := parseJSONLines[imageInfo](output)
	if err != nil {
		return "", err
	}

	// docker prints one row per tag; group the rows by ID, keeping docker's order.
	var ids []string
	first := make(map[string]imageInfo)
	tags := make(map[string][]string)
	matched := make(map[string]bool)
	for _, img := range images {
		if _, ok := first[img.ID]; !ok {
			first[img.ID] = img
			ids = append(ids, img.ID)
		}
		tag := img.Repository + ":" + img.Tag
		tags[img.ID] = append(tags[img.ID], tag)
		if strings.Contains(tag, args.Name) {
			matched[img.ID] = true
		}
	}

	var sb strings.Builder
	for _, id := range ids {
		if !matched[id] {
			continue
		}
		img := first[id]
		fmt.Fprintf(&sb, "%s  %s  %s  containers: %s  %s\n", id, img.Size, img.CreatedAt, img.Containers, strings.Join(tags[id], ", "))
	}
	if sb.Len() == 0 {
		return noneFound("image", args.Name), nil
	}
	return sb.String(), nil
}

func handleListNetworks(ctx context.Context, exec docker.Executor, args listNetworksArgs) (string, error) {
	return listWithContainers(ctx, exec, "network", args.Name, func(c containerInfo) string { return c.Networks })
}

func handleListVolumes(ctx context.Context, exec docker.Executor, args listVolumesArgs) (string, error) {
	return listWithContainers(ctx, exec, "volume", args.Name, func(c containerInfo) string { return c.Mounts })
}

// listWithContainers lists "<kind> ls" names containing name, each with the containers
// (stopped ones too) whose uses() value, a comma-separated list, has that name.
func listWithContainers(ctx context.Context, exec docker.Executor, kind, name string, uses func(containerInfo) string) (string, error) {
	output, err := exec.Exec(ctx, kind, "ls", "--format", "{{json .}}")
	if err != nil {
		return "", fmt.Errorf("failed to list %ss: %w", kind, err)
	}
	resources, err := parseJSONLines[namedResource](output)
	if err != nil {
		return "", err
	}
	var names []string
	for _, r := range resources {
		if strings.Contains(r.Name, name) {
			names = append(names, r.Name)
		}
	}
	if len(names) == 0 {
		return noneFound(kind, name), nil
	}

	// --no-trunc: without it docker cuts long volume names in Mounts and they match nothing.
	output, err = exec.Exec(ctx, "ps", "-a", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return "", fmt.Errorf("failed to list containers: %w", err)
	}
	containers, err := parseJSONLines[containerInfo](output)
	if err != nil {
		return "", err
	}
	users := make(map[string][]string)
	for _, c := range containers {
		label := c.Names
		if c.State != "running" {
			label += " (" + c.State + ")"
		}
		for _, used := range strings.Split(uses(c), ",") {
			// Mounts repeats a volume mounted at more than one path.
			if !slices.Contains(users[used], label) {
				users[used] = append(users[used], label)
			}
		}
	}

	var sb strings.Builder
	for _, n := range names {
		list := "(no containers)"
		if len(users[n]) > 0 {
			list = strings.Join(users[n], ", ")
		}
		fmt.Fprintf(&sb, "%s: %s\n", n, list)
	}
	return sb.String(), nil
}

func registerListResources(server *mcp.Server, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_images",
		Description: "List Docker images (read-only), one line per image ID: ID, size, created time, number of containers using it (stopped ones included) and all its repository:tag names. Untagged images show as <none>:<none>.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args listImagesArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleListImages(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_networks",
		Description: `List Docker networks (read-only) with the containers using each one. Stopped containers are included with their state, e.g. "db (exited)".`,
	}, func(ctx context.Context, req *mcp.CallToolRequest, args listNetworksArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleListNetworks(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_volumes",
		Description: `List Docker volumes (read-only) with the containers using each one. Stopped containers are included with their state, e.g. "db (exited)".`,
	}, func(ctx context.Context, req *mcp.CallToolRequest, args listVolumesArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleListVolumes(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})
}
