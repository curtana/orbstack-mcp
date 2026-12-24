# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

orbstack-mcp is a Go-based MCP (Model Context Protocol) server for OrbStack that enables AI assistants to operate, monitor, and debug Docker containers. It exposes 21 tools via the MCP stdio transport, built on the [official MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) (`mcp` package).

## How We Work

Follow `docs/process/TEAMS.md` (in Korean): PM session + `designer`/`developer`/`verifier`/`deployer` agents in `.claude/agents/`, Git Flow (`feature/<issue>-<name>` → `develop` → `release/X.Y.Z` → `main`), feature docs under `docs/features/<issue>-<name>/`, work logs via `scripts/worklog.sh`, pre-release check `scripts/release_check.sh`. Start from `docs/HANDOFF.md`. This repo is a fork: always pass `--repo curtana/orbstack-mcp` to `gh`. Production is `~/.local/bin/orbstack-mcp`, a symlink to a versioned binary `orbstack-mcp-X.Y.Z`.

Full check (all teams): `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

## Build & Test Commands

```bash
go build ./...                    # Build all packages
go build -o orbstack-mcp .       # Build binary
go test ./... -v                  # Run all tests
go test ./tools -v -run TestName # Run a single test
```

Go version: 1.25+ (go.mod), toolchain managed via `.tool-versions`.

## Architecture

Three-layer design:

```
main.go → mcp.Server (stdio transport)
  ↓
tools/  → 21 tool handlers + registration
  ↓
docker/ → Executor interface (CLI impl + Mock for tests)
```

**Entry point** (`main.go`): Creates `mcp.Server`, injects the `docker.CLI` executors for docker (`docker.NewCLI`) and orbctl (`docker.NewOrbctlCLI`), registers all tools via `tools.RegisterAll()`, runs stdio transport.

**`docker/` package**: Defines the `Executor` interface with `Exec` (stdout), `ExecCombined` (stdout+stderr), `ExecCombinedEnv` (ExecCombined plus extra `NAME=value` env on top of `os.Environ()`) and `ExecResult` (stdout, stderr and exit code separately; a non-zero exit is not an error) methods. `CLI` is the real implementation using `exec.CommandContext`. `Mock` is for tests — register expected command→output pairs with `mock.On("args", output, err)`. `ExecResult` responses are registered with `mock.OnResult("args", docker.Result{…}, err)`. `ExecCombinedEnv` calls use the same `On` keys; `mock.Envs()` returns the env each one got. `CLI` runs the binary it was created for (`docker` or `orbctl`); tests use a separate `Mock` for each.

**`tools/` package**: Each tool file follows a consistent pattern:
1. `xxxArgs` struct with `json` + `jsonschema` tags (schema auto-generated from struct tags)
2. `handleXxx(ctx, exec, args) (string, error)` — pure logic, testable via mock executor
3. `registerXxx(server, exec)` — wires handler into MCP server via `mcp.AddTool`

All tools return text (not structured data). The register function returns the handler error as is (`return nil, nil, err`); the SDK turns it into a `CallToolResult` with `IsError: true` and the error text as its only `TextContent`.

## Adding a New Tool

1. Create `tools/new_tool.go` following the args struct → handler → register pattern
2. Create `tools/new_tool_test.go` using `docker.NewMock()` and `mock.On()`
3. Add `registerNewTool(server, exec)` call in `tools/register.go`

## Key Design Decisions

- **Docker commands use `exec.CommandContext` with explicit args** — no shell interpolation, safe from injection
- **Compose project discovery**: Tools find working directories via `com.docker.compose.project.working_dir` container label; `compose_up` and `compose_service` also accept an explicit `working_dir` (used instead of discovery) so a project with no containers can be started; `compose_up`, `compose_down` and `compose_service` take `files` (`-f`, relative paths joined to the working directory) and `env` (added to the docker compose process environment, values not echoed)
- **Env values masked by default**: `container_inspect` shows `Config.Env` as `KEY=***` in the env and all sections (tool output goes to the LLM); `show_env_values: true` shows values
- **`ExecCombined` for logs**: `docker logs` writes to stderr, so log-related tools use `ExecCombined`
- **OrbStack and per-service control**: `orbstack_status` is read-only and stops at the first failing command (e.g. `orbctl status` prints `Stopped`); `container_start`/`container_stop` change one container; `compose_service` changes one service (`up -d --no-deps`, `stop`, `restart --no-deps`); `compose_up` and `compose_service` up add `--build` when `build: true`
- **Mock keyed by joined args**: `docker.Mock` uses `strings.Join(args, " ")` as lookup key — test registrations must match exact arg strings
- **Input validation errors are tool results**: since go-sdk v1.5.0 a missing required key or a wrong argument type returns `IsError: true` with the SDK's `validating "arguments": …` text (not JSON-RPC -32602); empty required values are rejected by the handlers with their own message
- **`container_run` is a throwaway test runner**: always `docker run --rm` with a generated name `<name_prefix>-<8 hex>`; network `none` unless `bridge`; no privileged/cap/port/host-network args; bind mounts only under `ORBSTACK_MCP_MOUNT_ROOTS` (real paths via `filepath.EvalSymlinks`; `.secrets`, `run/secrets`, `docker.sock` refused in any letter case; `,` and line breaks refused); wait mode returns exit code + stdout/stderr cut to 16384 bytes each and kills the container by name on timeout (default 60s); exit code 125 (docker failed) is an error; `detach` hands off to `container_exec`/`container_stop`
- **Image/network/volume lists are read-only**: `list_images` groups `docker images -a` rows by ID and uses docker's `Containers` count; `list_networks`/`list_volumes` match names against `Networks`/`Mounts` of `docker ps -a --no-trunc` (without `--no-trunc` long volume names are cut and look unused); commands, labels and host mount paths are not output
