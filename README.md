# orbstack-mcp

MCP (Model Context Protocol) server for [OrbStack](https://orbstack.dev/) that enables AI assistants like Claude Code and Cursor to directly operate, monitor, and debug Docker containers.

Built with Go using the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## Features

- **21 tools** for comprehensive container management
- Works with OrbStack's Docker runtime out of the box
- Compose project awareness (grouping, project-level operations)
- Safe execution: no shell injection, commands run via `exec.CommandContext`
- Stdio transport for seamless integration with MCP clients

## Installation

This repository is a fork of [otsukatsuka/orbstack-mcp](https://github.com/otsukatsuka/orbstack-mcp). Build it from source:

```bash
git clone https://github.com/curtana/orbstack-mcp.git
cd orbstack-mcp
go build -o ~/.local/bin/orbstack-mcp .
```

This is for a first install. If you already manage versioned files with a symlink, don't run it (it follows the link and overwrites the current version file); build a versioned file and switch the link instead (see `docs/process/TEAMS.md`).

The module path is still upstream's (`github.com/otsukatsuka/orbstack-mcp`), so `go install github.com/otsukatsuka/orbstack-mcp@latest` installs the upstream code, without this fork's changes.

## Configuration

Point the MCP client at the built binary (stdio transport). After replacing the binary, reconnect the server in the client (Claude Code: `/mcp`; Claude Desktop: restart the app).

### Claude Code

```bash
claude mcp add --scope user orbstack -- ~/.local/bin/orbstack-mcp
```

This writes the server to `~/.claude.json`. For a single project, use a `.mcp.json` file in the project root with the same `mcpServers` entry as below.

### Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "/path/to/orbstack-mcp"
    }
  }
}
```

### Cursor

Add to your Cursor MCP settings (`.cursor/mcp.json`):

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "orbstack-mcp"
    }
  }
}
```

### Mount roots for `container_run`

`container_run` bind-mounts host paths only under the folders listed in the server's `ORBSTACK_MCP_MOUNT_ROOTS` environment variable: absolute paths separated by `:` (`~` is not expanded; symlinks are resolved). If it is unset or empty, every request with `mounts` is refused. Use dedicated test folders, not your home or workspace root: anything under a root, including secret files or sockets inside it, can be mounted. Paths containing `.secrets`, `run/secrets` or `docker.sock` (in any letter case), a comma or a line break are always refused.

Claude Code (if the server is already added, remove it first with `claude mcp remove --scope user orbstack`, or add the `env` key below to its entry in `~/.claude.json`):

```bash
claude mcp add --scope user orbstack -e ORBSTACK_MCP_MOUNT_ROOTS=/Users/you/mcp-mount-test -- ~/.local/bin/orbstack-mcp
```

Claude Desktop (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "/path/to/orbstack-mcp",
      "env": { "ORBSTACK_MCP_MOUNT_ROOTS": "/Users/you/mcp-mount-test" }
    }
  }
}
```

Reconnect the server after changing it (Claude Code: `/mcp`; Claude Desktop: restart the app).

## Tools

### Core

| Tool | Description |
|------|-------------|
| `list_containers` | List containers grouped by Compose project. Supports filtering by project name. |
| `list_images` | List images, one line per ID with all tags, size, created time and number of containers using it. Includes untagged images (`<none>:<none>`). |
| `list_networks` | List networks with the containers using each one (stopped ones marked with their state). |
| `list_volumes` | List volumes with the containers using each one (stopped ones marked with their state). |
| `get_logs` | Get container logs with tail/since/until/timestamps options. |
| `search_logs` | Search logs with regex patterns. Supports context lines (like `grep -C`). |
| `compose_logs` | Get merged logs for all services in a Compose project, prefixed with service names. |

### Debug

| Tool | Description |
|------|-------------|
| `container_exec` | Execute commands inside a container via `sh -c` (supports pipes/redirects). |
| `restart_service` | Restart a container with configurable timeout. |
| `container_stats` | Get CPU/memory/network/block I/O statistics snapshot. |

### Inspect & Troubleshoot

| Tool | Description |
|------|-------------|
| `container_inspect` | Get detailed container info with section filtering (env/ports/volumes/network/all). Env values are masked as `KEY=***` unless `show_env_values` is true. |
| `container_health` | Get health check configuration and recent check results. |
| `log_diff` | Compare logs between two time periods for regression debugging. |

### Compose & Events

| Tool | Description |
|------|-------------|
| `compose_up` | Start a Compose project (`build: true` rebuilds images first). Discovers the working directory from its containers, or takes `working_dir` when none remain (e.g. after `compose_down`). `files` (`-f`, relative to the working directory) and `env` (variables for compose `${VAR}` substitution, not echoed) select the compose files and variables. |
| `compose_down` | Stop a Compose project with optional volume removal. Takes the same `files` and `env` as `compose_up`. |
| `container_events` | Get container event history (start/stop/die/restart/OOM). |

### Control

| Tool | Description |
|------|-------------|
| `container_start` | Start one stopped container (`docker start`). |
| `container_stop` | Stop one running container (`docker stop`, default 10s timeout). |
| `compose_service` | `up`, `stop` or `restart` one service of a Compose project. Only that service changes (`--no-deps` for up/restart). On `up`, `build: true` rebuilds its image first. `up` does not start the services it depends on (up them too or use `compose_up`). Working directory as in `compose_up`. Takes the same `files` and `env` as `compose_up`. |
| `container_run` | Run a throwaway test container (`docker run --rm`). Waits and returns exit code, stdout, stderr (each cut to 16384 bytes; killed after `timeout`), or with `detach: true` starts it for `container_exec` and `container_stop`. Network `none` by default. Mounts only under `ORBSTACK_MCP_MOUNT_ROOTS` (see Configuration). |

### OrbStack

| Tool | Description |
|------|-------------|
| `orbstack_status` | Read-only: `orbctl status`, OrbStack version, Linux machines (`orbctl list`), `docker system df`. Needs `orbctl` (installed with OrbStack). |

### Arguments

| Tool | Required | Optional (default) |
|------|----------|--------------------|
| `list_containers` | — | `all` (true: include stopped), `project` |
| `list_images` | — | `name` (all; case-sensitive partial match on `repository:tag`) |
| `list_networks` | — | `name` (all; case-sensitive partial match) |
| `list_volumes` | — | `name` (all; case-sensitive partial match) |
| `get_logs` | `container` | `tail` (100), `since`, `until`, `timestamps` (false) |
| `search_logs` | `container`, `pattern` | `tail` (1000 lines fetched before filtering), `since`, `timestamps` (false), `context_lines` (0) |
| `compose_logs` | `project` | `tail` (100), `since`, `timestamps` (false) |
| `container_exec` | `container`, `command` | `user`, `workdir` |
| `restart_service` | `container` | `timeout` (10 seconds) |
| `container_stats` | — | `container` (empty: all running containers) |
| `container_inspect` | `container` | `section` (all), `show_env_values` (false) |
| `container_health` | `container` | — |
| `log_diff` | `container`, `period1_start`, `period1_end`, `period2_start`, `period2_end` | — |
| `compose_up` | `project` | `services` (all), `working_dir` (discovered from containers), `build` (false), `files` (compose's default file), `env` (none) |
| `compose_down` | `project` | `remove_volumes` (false), `files` (compose's default file), `env` (none) |
| `container_events` | — | `container`, `since` (1h), `until` (0s), `event_type` |
| `container_start` | `container` | — |
| `container_stop` | `container` | — |
| `compose_service` | `project`, `service`, `action` (`up`/`stop`/`restart`) | `working_dir` (discovered from containers), `build` (false, `up` only), `files` (compose's default file), `env` (none) |
| `container_run` | `image` | `command` (image's), `detach` (false), `user`, `read_only` (false), `mounts` (`[{host, container, ro}]`), `env` (`{name: value}`), `network` (`none`; or `bridge`), `pull` (`missing`), `name_prefix` (`omcp-run`), `timeout` (60 seconds, not with `detach`) |
| `orbstack_status` | — | — |

## Development

### Prerequisites

- Go 1.25+ (`go.mod`)
- Docker (via OrbStack)
- `orbctl` (comes with OrbStack; used only by `orbstack_status`)

### Run tests

```bash
go test ./... -v
```

### Build

```bash
go build ./...
```

## License

Apache 2.0 - see [LICENSE](LICENSE).
