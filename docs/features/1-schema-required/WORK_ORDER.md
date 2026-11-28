# WORK ORDER — #1 Tool schema required fields differ from descriptions

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Do not touch `docker/`, `main.go`, `go.mod`, tool names, descriptions, or output formats.

## Task 1 — Schema test (red)
- Files: new `tools/schema_test.go`
- Tests:
  - `TestToolsList_Required`: build `mcp.NewServer` + `RegisterAll(server, docker.NewMock())`, connect a client over `mcp.NewInMemoryTransports()`, call `ListTools`. Assert 13 tools, and each tool's `required` (order-insensitive, missing = empty) equals the table in LLD §4. Fails now on `container_stats` and `container_inspect`.
  - `TestCallTool_OptionalArgsOmitted`: same setup with `mock.On("stats --no-stream --format {{json .}}", <one stats JSON line>, nil)` and `mock.On("inspect mycontainer", inspectJSON, nil)`. `CallTool("container_stats", {})` and `CallTool("container_inspect", {"container":"mycontainer"})` each return no error and `IsError == false`. Fails now with `invalid params ... missing properties`.
- Done when: both tests compile and fail for the reasons above.

## Task 2 — Make optional args optional (green)
- Files: `tools/container_stats.go`, `tools/container_inspect.go`
- Change: add `omitempty` to `containerStatsArgs.Container` and `containerInspectArgs.Section` json tags (LLD §1). No handler change.
- Done when: Task 1 tests pass; existing tests still pass.

## Task 3 — Empty required args return IsError without calling docker
- Files: `tools/restart_service.go`, `tools/container_exec.go`, `tools/log_diff.go`, `tools/compose_logs.go`, `tools/compose_up_down.go` and their `_test.go` files.
- Tests first (no `mock.On` registrations; assert `err != nil`, message contains the text below, and `len(mock.Calls()) == 0`):
  - `TestHandleRestartService_EmptyContainer` → `container name or ID is required`
  - `TestHandleContainerExec_EmptyContainer` (Command "ls") → `container name or ID is required`
  - `TestHandleContainerExec_EmptyCommand` (Container "myapp") → `command is required`
  - `TestHandleLogDiff_EmptyArgs`: table test; start from all five fields set (`myapp`, `2h`, `1h`, `1h`, `now`) and blank one field per case → `container name or ID is required`, `period1_start is required`, `period1_end is required`, `period2_start is required`, `period2_end is required`
  - `TestHandleComposeLogs_EmptyProject` → `project is required`
  - `TestHandleComposeUp_EmptyProject` → `project is required`
  - `TestHandleComposeDown_EmptyProject` → `project is required`
- Change: add the checks at the top of each handler, before any `exec` call, in the order of LLD §2.
- Done when: all new tests pass.

## Task 4 — Verify script and VERIFY.md
- Files: new `verify/1_check.sh` (executable), `docs/features/1-schema-required/VERIFY.md`
- `verify/1_check.sh` runs: `go test ./tools -run 'TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestHandleRestartService_EmptyContainer|TestHandleContainerExec_Empty|TestHandleLogDiff_EmptyArgs|TestHandleComposeLogs_EmptyProject|TestHandleComposeUp_EmptyProject|TestHandleComposeDown_EmptyProject'`; exit 0 on pass, non-zero on fail.
- Done when: `verify/1_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

## Docs
- No README or `CLAUDE.md` change (no per-argument docs there; "12 tools" is out of scope).
