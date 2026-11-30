# WORK ORDER — #15 OrbStack control tools (status, container start/stop, per-service compose)

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code (if a red-only commit would break the build, commit red and green together and say so in VERIFY.md). Exact names, messages, args and texts are in the LLD section given per task.

Do not touch: `docker/mock.go`, the `Executor` interface methods, the 13 existing tool files and their tests (except `tools/schema_test.go` as in Tasks 2 and 6), `go.mod`. Do not add checks, retries, timeouts or other args beyond the LLD. Never run state-changing `orbctl` commands (`start`, `stop`, `restart`, `reset`, `delete`, `config`). Real Docker checks only on throwaway containers/projects named `omcp-verify-15-…` using the official `alpine:3.20` image only (pulled once beforehand with `docker pull alpine:3.20`, then run with `--pull never`; never use the user's app images), removed afterwards; never use the user's containers or Compose projects.

## Task 1 — `CLI` runs a named binary
- Files: `docker/cli.go`, new `docker/cli_test.go`, `docker/executor.go` (comment only).
- Tests first (package `docker`):
  - `TestNewCLINames`: `NewCLI().name == "docker"`, `NewOrbctlCLI().name == "orbctl"`.
  - `TestCLIExec_MissingBinaryNamedInError`: `c := &CLI{name: "omcp-missing-binary-15"}`; both `c.Exec(ctx, "status")` and `c.ExecCombined(ctx, "status")` return an error containing `omcp-missing-binary-15 status`.
- Change: add `name` field, `NewCLI` sets `docker`, new `NewOrbctlCLI` sets `orbctl`; run `exec.CommandContext(ctx, c.name, args...)`; error prefix uses `c.name` (LLD §1).
- Done when: both tests pass; `go build ./...` passes.

## Task 2 — Second executor through `RegisterAll`
- Files: `main.go`, `tools/register.go`, `tools/schema_test.go` (helper only).
- Change: `RegisterAll(server *mcp.Server, exec, orb docker.Executor)`; `main.go` passes `docker.NewOrbctlCLI()` as `orb` (LLD §2). In `tools/schema_test.go` add `connectTestClientWithOrb(t, mock, orb *docker.Mock)` calling `RegisterAll(server, mock, orb)`, and make `connectTestClient(t, mock)` call it with `docker.NewMock()`.
- Test: no new test; existing `TestToolsList_Required`, `TestCallTool_OptionalArgsOmitted`, `TestCallTool_ContainerInspectMasksByDefault` still pass.
- Done when: `go build ./... && go test ./...` passes.

## Task 3 — `orbstack_status`
- Files: new `tools/orbstack_status.go`, new `tools/orbstack_status_test.go`, `tools/register.go` (`registerOrbstackStatus(server, orb, exec)`).
- Tests first (`orb := docker.NewMock()`, `dk := docker.NewMock()`; LLD §7):
  - `TestHandleOrbstackStatus_Running`: `orb.On("status", "Running\n", nil)`, `orb.On("version", "Version: 2.2.5 (2020500)\nCommit: abc123 (v2.2.5)\n", nil)`, `orb.On("list", "", nil)`, `dk.On("system df", "TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          16        16        10.52GB   0B (0%)\n", nil)`. Assert result contains, in this order, `Status: Running`, `Version: 2.2.5`, `No machines.`, `Docker disk usage:`, `Images`.
  - `TestHandleOrbstackStatus_WithMachines`: same but `orb.On("list", "ubuntu  running  ubuntu  noble  arm64\n", nil)`; contains `ubuntu  running`, not `No machines.`.
  - `TestHandleOrbstackStatus_Stopped`: only `orb.On("status", "", fmt.Errorf("orbctl status: exit status 1: Stopped\n"))`. Error contains `orbctl status failed` and `Stopped`; `len(orb.Calls()) == 1`, `len(dk.Calls()) == 0`.
  - `TestHandleOrbstackStatus_VersionFails`: `status` ok, `orb.On("version", "", fmt.Errorf("boom"))`. Error contains `orbctl version failed`; `len(orb.Calls()) == 2`, `len(dk.Calls()) == 0`.
  - `TestHandleOrbstackStatus_DiskUsageFails`: orb calls ok, `dk.On("system df", "", fmt.Errorf("boom"))`. Error contains `docker system df failed`.
- Change: `orbstackStatusArgs struct{}`, `handleOrbstackStatus(ctx, orb, exec, args)` calling `orb.ExecCombined("status")`, `orb.Exec("version")`, `orb.Exec("list")`, `exec.Exec("system", "df")` in order, stopping at the first error; output format and Description exactly as LLD §3.
- Done when: the five tests pass.

## Task 4 — `container_start` and `container_stop`
- Files: new `tools/container_start_stop.go`, new `tools/container_start_stop_test.go`, `tools/register.go` (`registerContainerStartStop(server, exec)`).
- Tests first:
  - `TestHandleContainerStart`: `mock.On("start web", "web\n", nil)`; result `Started container web`; `mock.Calls()` is exactly one call `["start", "web"]`.
  - `TestHandleContainerStop`: `mock.On("stop web", "web\n", nil)`; result `Stopped container web`; exactly one call `["stop", "web"]`.
  - `TestHandleContainerStart_Empty`, `TestHandleContainerStop_Empty`: `Container: ""` → error `container name or ID is required`; no calls.
  - `TestHandleContainerStart_Error`, `TestHandleContainerStop_Error`: `mock.On("start ghost", "", fmt.Errorf("docker start: exit status 1: Error response from daemon: No such container: ghost"))` (and the `stop ghost` equivalent); error contains `start failed` / `stop failed` and `No such container: ghost`.
- Change: `containerStartStopArgs{Container string `json:"container" ...`}` (no `omitempty`), handlers and Descriptions as LLD §4. Use `exec.Exec`.
- Done when: the six tests pass.

## Task 5 — `compose_service`
- Files: new `tools/compose_service.go`, new `tools/compose_service_test.go`, `tools/register.go` (`registerComposeService(server, exec)`).
- Tests first (discovery fixture as in LLD §7: `ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject` → container `abc123`, `inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123` → `/home/user/myproject\n`):
  - `TestHandleComposeService_Up`: `mock.On("compose --project-directory /home/user/myproject -p myproject up -d --no-deps web", "Container myproject-web-1 Started\n", nil)`; result contains `Compose service "web" in project "myproject": up done (workdir: /home/user/myproject)` and `Container myproject-web-1 Started`; the last call joined equals that key.
  - `TestHandleComposeService_Stop`: key `compose --project-directory /home/user/myproject -p myproject stop web`; result contains `stop done`.
  - `TestHandleComposeService_Restart`: key `compose --project-directory /home/user/myproject -p myproject restart --no-deps web`; result contains `restart done`.
  - `TestHandleComposeService_WorkingDir`: no discovery fixture; `mock.On("compose --project-directory /srv/app -p myproject up -d --no-deps web", "", nil)`, `WorkingDir: "/srv/app"`; success and exactly one call.
  - `TestHandleComposeService_Validation` (table): missing project → `project is required`; missing service → `service is required`; missing action → `action is required`; `Action: "down"` → `unknown action "down"`; `Action: "Up"` → `unknown action "Up"`. No calls in any case.
  - `TestHandleComposeService_NoContainers`: `mock.On("ps -a --format {{json .}} --filter label=com.docker.compose.project=ghost", "", nil)`, project `ghost`; error contains `no containers found` and `pass working_dir`.
  - `TestHandleComposeService_ComposeFails`: `stop` key returns `fmt.Errorf("boom")`; error contains `compose stop failed`.
- Change: `composeServiceArgs` (Project, Service, Action required without `omitempty`; WorkingDir `omitempty`; tags exactly as LLD §5), validation order, `discoverWorkDir` + `errNoProjectContainers` hint, args per action, `exec.ExecCombined`, result format and Description as LLD §5 (the Description ends with the sentence `up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.` — PM decision on QUESTIONS 3). Do not modify `compose_up_down.go`.
- Done when: all seven tests pass.

## Task 6 — Schema and MCP-level check
- Files: `tools/schema_test.go`.
- Tests:
  - `TestToolsList_Required`: add `"orbstack_status": nil`, `"container_start": {"container"}`, `"container_stop": {"container"}`, `"compose_service": {"project", "service", "action"}` (17 tools).
  - New `TestCallTool_OrbstackStatus`: orb mock with `status`/`version`/`list` and docker mock with `system df` as in Task 3; `connectTestClientWithOrb`; `CallTool` `orbstack_status` with `Arguments: map[string]any{}`; no error, `IsError` false, first `*mcp.TextContent` contains `Status: Running`.
- Done when: both pass.

## Task 7 — Docs
- Files: `README.md`, `CLAUDE.md` — exact texts in LLD §8 (tool count 13 → 17, new `Control` and `OrbStack` tables, four Arguments rows, `orbctl` prerequisite; CLAUDE.md counts, entry point, `docker/` sentence, one Key Design Decisions line).
- Done when: `grep -c '13 tool' README.md CLAUDE.md` finds none; every tool in `tools/list` appears in README tool and Arguments tables.

## Task 8 — Verify script and VERIFY.md
- Files: new `verify/15_check.sh` (executable), new `docs/features/15-orbstack-control/VERIFY.md`.
- `verify/15_check.sh` runs `go test ./docker -run 'TestNewCLINames|TestCLIExec_MissingBinaryNamedInError' -v` and `go test ./tools -run 'TestHandleOrbstackStatus|TestHandleContainerStart|TestHandleContainerStop|TestHandleComposeService|TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault' -v`; exit 0 on pass, non-zero on fail (`set -eu`).
- What the verify function covers: exact docker/orbctl args for each tool (only the named container/service; `--no-deps` on up/restart), no calls after a failed `orbctl status` or on empty/invalid input, 17 tools with the required fields above.
- VERIFY.md also lists the short real checks for the verifier (SRS AC-6). Before them: `docker pull alpine:3.20` (official image, about 4MB; not present on this Mac). Use only this image, always with `--pull never`; do not use the user's app images.
  1. `orbstack_status` over stdio on this Mac returns `Status: Running` and the df table (read-only).
  2. `docker run -d --pull never --name omcp-verify-15-c alpine:3.20 sleep 600` (no `--rm`, so it survives the stop); `container_stop` → `Stopped container omcp-verify-15-c` and state `exited`; `container_start` → `Started container omcp-verify-15-c` and state `running`; then `docker rm -f omcp-verify-15-c`.
  3. A throwaway Compose project `omcp-verify-15` in a temp dir with services `a` and `b` (`b` `depends_on` `a` with `restart: true`, image `alpine:3.20` with `pull_policy: never`, `sleep` command): `compose_service` `restart a` leaves `b`'s `StartedAt` unchanged; `stop a` leaves `b` running; after `stop a`, `up b` leaves `a` stopped. Remove with `docker compose -p omcp-verify-15 down` afterwards.
- Done when: `verify/15_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
