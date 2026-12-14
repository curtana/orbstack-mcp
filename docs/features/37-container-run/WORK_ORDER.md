# WORK ORDER — #37 `container_run` (throwaway test container)

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Exact names, tags, messages and arg orders are in the LLD. Do not change `main.go`, other tools, or existing `Exec`/`ExecCombined` behaviour. Do not add retries, caches, extra checks, a max timeout, or a test Docker stack. Do not edit any real MCP client config.

Test conventions for `tools/container_run_test.go`:
- Helper `setRunSuffix(t, "abcd1234")` replaces `runSuffix` and restores it with `t.Cleanup`. Default name is then `omcp-run-abcd1234`.
- Mount tests build real folders under `t.TempDir()` and set the roots with `t.Setenv("ORBSTACK_MCP_MOUNT_ROOTS", ...)`. Compute `real, _ := filepath.EvalSymlinks(dir)` for Mock keys (on macOS `t.TempDir()` is under a symlinked `/var`). No `t.Parallel()`.
- `K0 = "run --rm --name omcp-run-abcd1234 --pull missing --network none alpine:3.20"`.

## Task 1 — `ExecResult` in `docker/`
- Files: `docker/executor.go`, `docker/cli.go`, `docker/mock.go`, `docker/cli_test.go`
- Tests first (`docker/cli_test.go`, real `sh`, no docker):
  - `TestCLIExecResult_StreamsAndExitCode`: `c := &CLI{name: "sh"}`; `c.ExecResult(ctx, "-c", "echo out; echo err >&2; exit 3")` → `err == nil`, `Stdout == "out\n"`, `Stderr == "err\n"`, `ExitCode == 3`.
  - `TestCLIExecResult_ContextDeadline`: ctx with 200ms timeout; `c.ExecResult(ctx, "-c", "echo started; exec sleep 5")` → `errors.Is(err, context.DeadlineExceeded)`, `ExitCode == -1`, `Stdout == "started\n"`, returns in well under 5s.
  - `TestCLIExecResult_MissingBinary`: `&CLI{name: "omcp-missing-binary-37"}`, `ExecResult(ctx, "run")` → error contains `omcp-missing-binary-37 run`, `ExitCode == -1`.
  - `TestMockExecResult`: `m := NewMock(); m.OnResult("run x", Result{Stdout: "o", Stderr: "e", ExitCode: 2}, nil)` → `ExecResult(ctx, "run", "x")` returns it; `Calls()` has `["run","x"]`; `ExecResult(ctx, "other")` → error contains `unexpected docker command: docker other`; `m.On("a", "x", nil)` is not found by `ExecResult(ctx, "a")`.
- Change: LLD §2 exactly.
- Done when: new tests pass; `go test ./...` passes (all existing tests unchanged).

## Task 2 — `container_run` wait mode
- Files: `tools/container_run.go` (new), `tools/container_run_test.go` (new)
- Tests first:
  - `TestHandleContainerRun_WaitDefaults`: `mock.OnResult(K0, docker.Result{Stdout: "hi\n"}, nil)`; args `{Image: "alpine:3.20"}` → no error; result contains `Container omcp-run-abcd1234 exited with code 0`, `--- stdout ---\nhi\n`, `--- stderr ---\n(empty)`.
  - `TestHandleContainerRun_WaitAllOptions`: roots `"relative:/omcp-no-such-root-37:" + root` (first two entries are skipped); file `root/data/a.txt`; args `{Image: "alpine:3.20", Command: []string{"cat", "/data/a.txt"}, User: "10001", ReadOnly: true, Network: "bridge", Pull: "never", NamePrefix: "omcp-verify-37-x", Env: map[string]string{"B": "2", "A": "1"}, Mounts: []runMount{{Host: root + "/data", Container: "/data", ReadOnly: true}}}`; `mock.OnResult("run --rm --name omcp-verify-37-x-abcd1234 --pull never --network bridge --read-only --user 10001 -e A=1 -e B=2 --mount type=bind,source=" + realData + ",target=/data,readonly alpine:3.20 cat /data/a.txt", docker.Result{Stdout: "v1\n"}, nil)` → no error, contains `v1`.
  - `TestHandleContainerRun_NonZeroExitIsResult`: `mock.OnResult(K0, docker.Result{Stderr: "cat: can't open\n", ExitCode: 1}, nil)` → no error; contains `exited with code 1` and `can't open`.
  - `TestHandleContainerRun_DockerExit125IsError`: `docker.Result{Stderr: "Unable to find image\n", ExitCode: 125}` → error contains `docker exit code 125` and `Unable to find image`.
  - `TestHandleContainerRun_ExecFails`: `mock.OnResult(K0, docker.Result{ExitCode: -1}, errors.New("docker run: exec: not found"))` → error contains `run failed` and `not found`; 1 call.
  - `TestHandleContainerRun_TimeoutKills`: `mock.OnResult(K0, docker.Result{Stdout: "partial\n", ExitCode: -1}, fmt.Errorf("docker run: %w", context.DeadlineExceeded))`; `mock.On("kill omcp-run-abcd1234", "omcp-run-abcd1234\n", nil)`; `Timeout: 5` → error contains `run timed out after 5 seconds`, `killed container omcp-run-abcd1234 (removed by --rm)`, `partial`; exactly 2 calls, second joined == `kill omcp-run-abcd1234`.
  - `TestHandleContainerRun_CanceledKillFails`: error wraps `context.Canceled`; `mock.On("kill omcp-run-abcd1234", "", errors.New("docker kill: exit status 1: No such container"))` → error contains `run was canceled`, `docker kill omcp-run-abcd1234 failed`, `No such container`.
  - `TestHandleContainerRun_DefaultTimeoutInMessage`: as `TimeoutKills` but `Timeout: 0` → error contains `run timed out after 60 seconds`.
  - `TestTruncateOutput`: `strings.Repeat("a", 20000)` → equals `strings.Repeat("a", 16384) + "\n... [truncated: showed 16384 of 20000 bytes]\n"`; `strings.Repeat("a", 16383) + "가" + "b"` → prefix is 16383 `a`s, contains `showed 16383 of 16387 bytes`, and `utf8.ValidString` is true; a 16384-byte string is returned unchanged.
  - `TestHandleContainerRun_TruncatesStreams`: `Stdout: strings.Repeat("a", 20000)` → result contains `showed 16384 of 20000 bytes` and does not contain `strings.Repeat("a", 16385)`.
  - `TestRunSuffix_Default`: real `runSuffix()` matches `^[0-9a-f]{8}$`; two calls differ.
- Change: LLD §1, §3, §4, §5 (wait branch), `truncateOutput`, `formatStreams`.
- Done when: tests above pass.

## Task 3 — Refusals and env values
- Files: `tools/container_run.go`, `tools/container_run_test.go`
- Tests first:
  - `TestHandleContainerRun_Rejects` (table; every case asserts error contains the given text and `len(mock.Calls()) == 0`). Layout: `base := t.TempDir()`, `root := base/root`, `outside := base/outside`, `root/ok/`, `root/.secrets/`, `root/run/secrets/`, file `root/docker.sock`, symlinks `root/out -> outside` and `root/hidden -> root/.secrets`; roots env = `root` unless stated.
    - `Image: ""` → `image is required`
    - `Image: "--privileged"` → `must not start with "-"`
    - `Network: "host"` → `network must be "none" or "bridge"`
    - `Env: {"": "v"}` → `env name "" is invalid`
    - `Env: {"A=B": "omcp-secret-value"}` → `env name "A=B" is invalid`, and error does not contain `omcp-secret-value`
    - roots env `""`, mount `root/ok` → `ORBSTACK_MCP_MOUNT_ROOTS is not set`
    - host `"ok"` (relative) → `must be absolute`
    - host `outside` → `is outside ORBSTACK_MCP_MOUNT_ROOTS`
    - host `root + "/../outside"` → `is outside ORBSTACK_MCP_MOUNT_ROOTS`
    - host `root/out` (symlink) → `is outside ORBSTACK_MCP_MOUNT_ROOTS`
    - host `root/nope` → `no such file or directory`
    - host `root/.secrets`, `root/run/secrets`, `root/docker.sock`, `root/hidden` (real path has `.secrets`) → `is not allowed`
    - host `root/.SECRETS`, `root/Run/Secrets`, `root/Docker.Sock` (letter case differs) → `is not allowed`
    - host `root/.\u017fecrets`, `root/run/\u017fecrets`, `root/docker.\u017fock` (U+017F LONG S, folds to `s`) and `root/docker.soc\u212a` (U+212A KELVIN SIGN, folds to `k`) → `is not allowed`. Write these as Go escapes in the test source. They are rejected at LLD §3 step 4 (before the path is resolved), so the result is the same on case-sensitive volumes.
    - container `"/data,source=/var/run"` → `must not contain ","`
    - host `root + "/ok,readonly=false"` → `must not contain ","`
    - container `"/data\n"` → `must not contain "," or line breaks`
    - container `"/data\r"` → `must not contain "," or line breaks`
    - host `root + "/ok\nx"` → `must not contain "," or line breaks`
    - container `""` → `mount host and container paths are required`
  - `TestHandleContainerRun_MountRootItself`: host == root → accepted; `mock.OnResult` key with `--mount type=bind,source=<realRoot>,target=/data` → no error.
  - `TestHandleContainerRun_EnvValueNotEchoed`: test constant `secret` (value `omcp-secret-value`), `Env: {"TOKEN": secret}`; key `run --rm --name omcp-run-abcd1234 --pull missing --network none -e TOKEN=<secret> alpine:3.20`, where `<secret>` is replaced by the constant's value. Three sub-cases with fresh mocks: (a) `Result{Stdout: "ok\n"}` → result does not contain the value; (b) `Result{Stderr: "docker: Error response from daemon: x\n", ExitCode: 125}` → error does not contain it; (c) DeadlineExceeded + `mock.On("kill omcp-run-abcd1234", "", nil)` → error does not contain it.
- Change: LLD §3 checks and `checkMount`/`mountRoots`/`blockedPath`/`foldPath`.
- Done when: tests pass.

## Task 4 — Detach mode
- Files: `tools/container_run.go`, `tools/container_run_test.go`
- Tests first:
  - `TestHandleContainerRun_Detach`: `mock.On("run -d --rm --name omcp-run-abcd1234 --pull missing --network none alpine:3.20 sleep 3600", "0123abcd\n", nil)`; args `{Image: "alpine:3.20", Command: []string{"sleep", "3600"}, Detach: true, Timeout: 1}` → no error; result contains `Started container omcp-run-abcd1234 (ID 0123abcd)`, `container_exec`, `container_stop`; exactly 1 call (no kill).
  - `TestHandleContainerRun_DetachFails`: same key, `mock.On(key, "", errors.New("docker run: exit status 125: Conflict"))` → error contains `run failed` and `Conflict`.
- Change: LLD §5 detach branch.
- Done when: tests pass.

## Task 5 — Register, schema tests, docs
- Files: `tools/container_run.go` (`registerContainerRun`, Description LLD §6), `tools/register.go`, `tools/schema_test.go`, `README.md`, `CLAUDE.md`
- Tests first (`tools/schema_test.go`):
  - `TestToolsList_Required`: add `"container_run": {"image"}` (18 tools).
  - `TestProtocolVersions_ListTools`: change the expected tool count from `17` to `18`.
  - `TestCallTool_ContainerRun`: `setRunSuffix(t, "abcd1234")`; `mock.OnResult("run --rm --name omcp-run-abcd1234 --pull missing --network none -e A=1 alpine:3.20 echo hi", docker.Result{Stdout: "hi\n"}, nil)`; call with `{"image": "alpine:3.20", "env": {"A": "1"}, "command": ["echo", "hi"]}` → not `IsError`, text contains `exited with code 0`. Second call `{"image": "alpine:3.20", "mounts": [{"host": "/x"}]}` → `IsError`, text contains `validating "arguments"`.
- Change: add `registerContainerRun(server, exec)` as the last line of `RegisterAll`; README and CLAUDE.md exactly as LLD §7.
- Done when: tests pass; README tool count, tables and Configuration section match the code; CLAUDE.md says 18 tools and has the new decision line.

## Task 6 — Verify script and VERIFY.md
- Files: new `verify/37_check.sh` (executable), `docs/features/37-container-run/VERIFY.md`
- `verify/37_check.sh` runs `go test ./docker -run 'TestCLIExecResult|TestMockExecResult' -v && go test ./tools -run 'TestHandleContainerRun|TestTruncateOutput|TestRunSuffix|TestToolsList_Required|TestCallTool_ContainerRun' -v`; exits 0 on pass, non-zero on fail. It does not call Docker.
- What the verifier checks: SRS AC-1 to AC-7 by the tests above (exact docker args, 125 handling, kill only `<name>` on timeout, refusals make no docker call, env values never in tool text, truncation mark), and AC-8 by a short real check written in VERIFY.md: `ORBSTACK_MCP_MOUNT_ROOTS` set to a temp folder, `alpine:3.20` with `pull: never`, `name_prefix: omcp-verify-37-…`; mount → read → edit/delete on host → read again; detach → `container_exec` → `container_stop`, then `docker ps -a --filter name=omcp-verify-37` is empty. No user containers touched.
- Done when: `verify/37_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
