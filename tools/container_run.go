package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/otsukatsuka/orbstack-mcp/docker"
)

type runMount struct {
	Host      string `json:"host" jsonschema:"absolute host path to bind-mount. Must be under a root listed in the server's ORBSTACK_MCP_MOUNT_ROOTS environment variable"`
	Container string `json:"container" jsonschema:"absolute path inside the container"`
	ReadOnly  bool   `json:"ro,omitempty" jsonschema:"mount read-only (default: false)"`
}

type containerRunArgs struct {
	Image      string            `json:"image" jsonschema:"image to run, e.g. alpine:3.20"`
	Command    []string          `json:"command,omitempty" jsonschema:"command and arguments after the image, passed as is without a shell (default: the image's command)"`
	Detach     bool              `json:"detach,omitempty" jsonschema:"start in the background and return its name; use container_exec, then container_stop (it is removed when it stops). Give a long-running command, e.g. sleep 3600 (default: false)"`
	User       string            `json:"user,omitempty" jsonschema:"user to run as, e.g. 10001 (default: the image's user)"`
	ReadOnly   bool              `json:"read_only,omitempty" jsonschema:"mount the container's root filesystem read-only (default: false)"`
	Mounts     []runMount        `json:"mounts,omitempty" jsonschema:"host folders or files to bind-mount"`
	Env        map[string]string `json:"env,omitempty" jsonschema:"environment variables as name to value. Do not put secrets here; values are not echoed by this tool"`
	Network    string            `json:"network,omitempty" jsonschema:"none or bridge (default: none)"`
	Pull       string            `json:"pull,omitempty" jsonschema:"image pull policy: missing, never or always (default: missing)"`
	NamePrefix string            `json:"name_prefix,omitempty" jsonschema:"container name prefix; a random 8-hex-digit suffix is added (default: omcp-run)"`
	Timeout    int               `json:"timeout,omitempty" jsonschema:"seconds to wait for the container to finish before killing it; not used with detach (default: 60)"`
}

const (
	runDefaultTimeout = 60
	runOutputLimit    = 16384
	runDefaultPrefix  = "omcp-run"
	mountRootsEnv     = "ORBSTACK_MCP_MOUNT_ROOTS"
)

// runSuffix returns 8 random lowercase hex digits (crypto/rand). Tests replace it.
var runSuffix = func() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func handleContainerRun(ctx context.Context, exec docker.Executor, args containerRunArgs) (string, error) {
	if args.Image == "" {
		return "", fmt.Errorf("image is required")
	}
	if strings.HasPrefix(args.Image, "-") {
		return "", fmt.Errorf("image %q must not start with \"-\"", args.Image)
	}
	network := args.Network
	if network == "" {
		network = "none"
	}
	if network != "none" && network != "bridge" {
		return "", fmt.Errorf("network must be \"none\" or \"bridge\", got %q", network)
	}
	pull := args.Pull
	if pull == "" {
		pull = "missing"
	}

	names := make([]string, 0, len(args.Env))
	for k := range args.Env {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if k == "" || strings.Contains(k, "=") {
			return "", fmt.Errorf("env name %q is invalid", k)
		}
	}

	var specs []string
	if len(args.Mounts) > 0 {
		roots := mountRoots()
		if len(roots) == 0 {
			return "", fmt.Errorf("mounts are refused: ORBSTACK_MCP_MOUNT_ROOTS is not set")
		}
		for _, m := range args.Mounts {
			spec, err := checkMount(m, roots)
			if err != nil {
				return "", err
			}
			specs = append(specs, spec)
		}
	}

	prefix := args.NamePrefix
	if prefix == "" {
		prefix = runDefaultPrefix
	}
	name := prefix + "-" + runSuffix()

	dockerArgs := []string{"run"}
	if args.Detach {
		dockerArgs = append(dockerArgs, "-d")
	}
	dockerArgs = append(dockerArgs, "--rm", "--name", name, "--pull", pull, "--network", network)
	if args.ReadOnly {
		dockerArgs = append(dockerArgs, "--read-only")
	}
	if args.User != "" {
		dockerArgs = append(dockerArgs, "--user", args.User)
	}
	for _, k := range names {
		dockerArgs = append(dockerArgs, "-e", k+"="+args.Env[k])
	}
	for _, s := range specs {
		dockerArgs = append(dockerArgs, "--mount", s)
	}
	dockerArgs = append(dockerArgs, args.Image)
	dockerArgs = append(dockerArgs, args.Command...)

	if args.Detach {
		out, err := exec.Exec(ctx, dockerArgs...)
		if err != nil {
			return "", fmt.Errorf("run failed: %w", err)
		}
		return fmt.Sprintf("Started container %s (ID %s) in the background with --rm.\nUse container_exec with container %s, then container_stop; it is removed when it stops.", name, strings.TrimSpace(out), name), nil
	}

	timeout := args.Timeout
	if timeout <= 0 {
		timeout = runDefaultTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()
	res, err := exec.ExecResult(runCtx, dockerArgs...)
	if err != nil {
		var reason string
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			reason = "timed out after " + strconv.Itoa(timeout) + " seconds"
		case errors.Is(err, context.Canceled):
			reason = "was canceled"
		default:
			return "", fmt.Errorf("run failed: %w", err)
		}
		killNote := "killed container " + name + " (removed by --rm)"
		if _, kerr := exec.Exec(context.WithoutCancel(ctx), "kill", name); kerr != nil {
			killNote = "docker kill " + name + " failed: " + kerr.Error()
		}
		return "", fmt.Errorf("run %s; %s\n%s", reason, killNote, formatStreams(res))
	}
	if res.ExitCode == 125 {
		return "", fmt.Errorf("run failed (docker exit code 125): %s", truncateOutput(res.Stderr))
	}
	return fmt.Sprintf("Container %s exited with code %d\n%s", name, res.ExitCode, formatStreams(res)), nil
}

// mountRoots returns the real paths of the allowed mount roots.
func mountRoots() []string {
	var roots []string
	for _, r := range filepath.SplitList(os.Getenv(mountRootsEnv)) {
		if !filepath.IsAbs(r) {
			continue
		}
		real, err := filepath.EvalSymlinks(r)
		if err != nil {
			continue
		}
		roots = append(roots, real)
	}
	return roots
}

// checkMount checks a mount against the allowed roots and returns the --mount value.
func checkMount(m runMount, roots []string) (string, error) {
	errBadChar := fmt.Errorf("mount paths must not contain \",\" or line breaks")
	if m.Host == "" || m.Container == "" {
		return "", fmt.Errorf("mount host and container paths are required")
	}
	if strings.ContainsAny(m.Host, ",\r\n") || strings.ContainsAny(m.Container, ",\r\n") {
		return "", errBadChar
	}
	if !filepath.IsAbs(m.Host) {
		return "", fmt.Errorf("mount host path %q must be absolute", m.Host)
	}
	errBlocked := fmt.Errorf("mount host path %q is not allowed (.secrets, run/secrets or docker.sock)", m.Host)
	clean := filepath.Clean(m.Host)
	if blockedPath(clean) {
		return "", errBlocked
	}
	real, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", fmt.Errorf("mount host path %q: %w", m.Host, err)
	}
	if blockedPath(real) {
		return "", errBlocked
	}
	if strings.ContainsAny(real, ",\r\n") {
		return "", errBadChar
	}
	inside := false
	for _, r := range roots {
		if real == r || strings.HasPrefix(real, r+string(filepath.Separator)) {
			inside = true
			break
		}
	}
	if !inside {
		return "", fmt.Errorf("mount host path %q is outside ORBSTACK_MCP_MOUNT_ROOTS", m.Host)
	}
	spec := "type=bind,source=" + real + ",target=" + m.Container
	if m.ReadOnly {
		spec += ",readonly"
	}
	return spec, nil
}

// foldPath replaces each rune with the smallest rune of its unicode.SimpleFold
// orbit (Unicode simple case folding, the same rule as strings.EqualFold).
func foldPath(p string) string {
	var b strings.Builder
	for _, r := range p {
		m := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < m {
				m = f
			}
		}
		b.WriteRune(m)
	}
	return b.String()
}

// blockedPath reports whether p contains .secrets, run/secrets or docker.sock
// in any letter case (APFS compares names with case folding).
func blockedPath(p string) bool {
	fp := foldPath(p)
	return strings.Contains(fp, foldPath(".secrets")) ||
		strings.Contains(fp, foldPath("run/secrets")) ||
		strings.Contains(fp, foldPath("docker.sock"))
}

// truncateOutput keeps the first runOutputLimit bytes of s (not cutting a UTF-8
// character) and appends a mark saying how much was shown.
func truncateOutput(s string) string {
	if len(s) <= runOutputLimit {
		return s
	}
	cut := runOutputLimit
	for !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + fmt.Sprintf("\n... [truncated: showed %d of %d bytes]\n", cut, len(s))
}

func formatStreams(r docker.Result) string {
	var b strings.Builder
	writeStream := func(title, s string) {
		b.WriteString("--- " + title + " ---\n")
		if s == "" {
			b.WriteString("(empty)\n")
			return
		}
		s = truncateOutput(s)
		b.WriteString(s)
		if !strings.HasSuffix(s, "\n") {
			b.WriteString("\n")
		}
	}
	writeStream("stdout", r.Stdout)
	writeStream("stderr", r.Stderr)
	return b.String()
}

func registerContainerRun(server *mcp.Server, exec docker.Executor) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "container_run",
		Description: "Run a throwaway test container with docker run --rm. By default waits for it to finish (up to timeout seconds, then the container is killed) and returns the exit code, stdout and stderr (each cut to 16384 bytes). With detach: true it starts in the background; then use container_exec and container_stop, and it is removed when it stops. network is none unless set to bridge. Host paths in mounts must be under a root listed in the server's ORBSTACK_MCP_MOUNT_ROOTS environment variable (absolute, symlinks resolved); paths containing .secrets, run/secrets or docker.sock (any letter case), a comma or a line break are refused. Env values are not echoed by this tool.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args containerRunArgs) (*mcp.CallToolResult, any, error) {
		result, err := handleContainerRun(ctx, exec, args)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})
}
