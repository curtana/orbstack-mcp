package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type listImagesArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only images with a repository:tag containing this text (case-sensitive; <none> matches untagged images)"`
}

type imageInfo struct {
	ID         string `json:"ID"`
	Repository string `json:"Repository"`
	Tag        string `json:"Tag"`
	Size       string `json:"Size"`
	CreatedAt  string `json:"CreatedAt"`
	Containers string `json:"Containers"`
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
