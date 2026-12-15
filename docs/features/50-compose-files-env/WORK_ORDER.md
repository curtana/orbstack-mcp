# WORK ORDER — #50 `files` and `env` for compose_up, compose_down, compose_service

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Do not touch `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, `tools/container_run.go`, other tools, or output formats. Do not change existing `On` keys in tests. Do not add path checks, timeouts, retries or extra validation beyond the env-name check. Do not run compose against any user project.

Example values (not real): project `acct-a1`, working dir `/srv/app`, file `compose.account.yaml`, env `{"APP_ACCT": "a1", "APP_ACCT_PORT": "18080"}` → env entries `[]string{"APP_ACCT=a1", "APP_ACCT_PORT=18080"}` (sorted by name). Discovery fixtures are the existing ones (`newComposeServiceMock()`: project `myproject` → `/home/user/myproject`).

## Task 1 — `ExecCombinedEnv` in docker/
- Files: `docker/executor.go`, `docker/cli.go`, `docker/mock.go`, `docker/cli_test.go`, new `docker/mock_test.go`
- Tests first:
  - `TestCLIExecCombinedEnv_AddsToEnviron` (cli_test.go): `t.Setenv("OMCP_TEST_INHERITED", "kept")`; `c := &CLI{name: "sh"}`; `out, err := c.ExecCombinedEnv(ctx, []string{"OMCP_TEST_ADDED=added"}, "-c", "echo $OMCP_TEST_INHERITED $OMCP_TEST_ADDED")`. Assert no error and `out == "kept added\n"`.
  - `TestCLIExecCombinedEnv_Overrides`: `t.Setenv("OMCP_TEST_OVER", "old")`; env `[]string{"OMCP_TEST_OVER=new"}`; `"-c", "echo $OMCP_TEST_OVER"` → `"new\n"`.
  - `TestCLIExecCombined_InheritsEnviron`: `t.Setenv("OMCP_TEST_INHERITED", "kept")`; `c.ExecCombined(ctx, "-c", "echo $OMCP_TEST_INHERITED")` → `"kept\n"`.
  - Existing `TestCLIExec_MissingBinaryNamedInError` must still pass; add the same assertion for `ExecCombinedEnv(ctx, []string{"A=b"}, "status")` (error contains `omcp-missing-binary-15 status`, not `A=b`).
  - `TestMockExecCombinedEnv_RecordsEnv` (mock_test.go): `m := NewMock(); m.On("compose ps", "ok", nil)`; call `m.ExecCombinedEnv(ctx, []string{"A=1"}, "compose", "ps")` then `m.ExecCombined(ctx, "compose", "ps")`. Assert output `"ok"`, `len(m.Calls()) == 2`, `m.Envs()` equals `[][]string{{"A=1"}}`.
- Change: LLD §1. `CLI.ExecCombined` delegates to `ExecCombinedEnv(ctx, nil, args...)`; error text unchanged.
- Done when: `go test ./docker` passes; `go vet ./...` passes (both types satisfy `Executor`).

## Task 2 — helpers and compose_up
- Files: `tools/compose_up_down.go`, `tools/compose_up_down_test.go`
- Tests first:
  - `TestComposeEnv`: table — nil → nil, no error; `{"B":"2","A":"1"}` → `["A=1","B=2"]`; `{"":"x"}` → error containing `env name "" is invalid`; `{"A=B":"x"}` → error containing `env name "A=B" is invalid`.
  - `TestComposeFileArgs`: `composeFileArgs("/srv/app", nil)` → nil; `[]string{"compose.account.yaml", "/abs/other.yaml", "sub/x.yaml"}` → `["-f","/srv/app/compose.account.yaml","-f","/abs/other.yaml","-f","/srv/app/sub/x.yaml"]`.
  - `TestHandleComposeUp_FilesEnv`: `mock := docker.NewMock()`; `mock.On("compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml up -d --build", "Container acct-a1-app-1 Started\n", nil)`. Call `composeUpArgs{Project: "acct-a1", WorkingDir: "/srv/app", Files: []string{"compose.account.yaml"}, Env: map[string]string{"APP_ACCT": "a1", "APP_ACCT_PORT": "18080"}, Build: true}`. Assert no error; `len(mock.Calls()) == 1`; `mock.Envs()[0]` equals `[]string{"APP_ACCT=a1", "APP_ACCT_PORT=18080"}`; result contains `Compose project "acct-a1" started (workdir: /srv/app)` and does not contain `18080`.
  - `TestHandleComposeUp_FilesDiscovered`: `mock := newComposeServiceMock()`; `mock.On("compose --project-directory /home/user/myproject -p myproject -f /home/user/myproject/a.yaml -f /home/user/myproject/b.yaml up -d web", "", nil)`. Call `composeUpArgs{Project: "myproject", Files: []string{"a.yaml", "b.yaml"}, Services: []string{"web"}}`. Assert no error and `lastCall(mock)` equals the key.
  - `TestHandleComposeUp_InvalidEnvName`: `mock := docker.NewMock()`; call `composeUpArgs{Project: "acct-a1", WorkingDir: "/srv/app", Env: map[string]string{"A=B": "x"}}`. Assert error contains `env name "A=B" is invalid` and `len(mock.Calls()) == 0`.
  - `TestHandleComposeUp_NoEnvPassesNil`: `mock.On("compose --project-directory /srv/app -p myproject up -d", "", nil)`; call with `WorkingDir: "/srv/app"` only; assert `mock.Envs()` equals `[][]string{nil}`.
- Change: add `Files`/`Env` to `composeUpArgs` (exact tags LLD §2); add `composeEnv`, `composeFileArgs` (LLD §3); update `handleComposeUp` (LLD §4) to use `ExecCombinedEnv`; update Description (LLD §7).
- Done when: new tests and all existing `TestHandleComposeUp_*` pass unchanged.

## Task 3 — compose_down
- Files: same as Task 2
- Tests first:
  - `TestHandleComposeDown_FilesEnv`: `mock := newComposeServiceMock()`; `mock.On("compose --project-directory /home/user/myproject -p myproject -f /home/user/myproject/compose.account.yaml down --volumes", "", nil)`. Call `composeDownArgs{Project: "myproject", RemoveVolumes: true, Files: []string{"compose.account.yaml"}, Env: map[string]string{"APP_ACCT": "a1"}}`. Assert no error; `lastCall(mock)` equals the key; last of `mock.Envs()` equals `[]string{"APP_ACCT=a1"}`.
  - `TestHandleComposeDown_InvalidEnvName`: `Env: {"": "x"}` → error `env name "" is invalid`, `len(mock.Calls()) == 0` (no discovery either).
- Change: add fields to `composeDownArgs`; update `handleComposeDown`; update Description.
- Done when: new tests and all existing `TestHandleComposeDown_*` pass unchanged.

## Task 4 — compose_service
- Files: `tools/compose_service.go`, `tools/compose_service_test.go`
- Tests first:
  - `TestHandleComposeService_FilesEnv`: table over actions, `WorkingDir: "/srv/app"`, `Files: []string{"compose.account.yaml"}`, `Env: {"APP_ACCT": "a1"}`:
    - `up` + `Build: true` → `mock.On("compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml up -d --no-deps --build app", "", nil)`
    - `stop` → `mock.On("compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml stop app", "", nil)`
    - `restart` → `mock.On("compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml restart --no-deps app", "", nil)`
    For each, new mock; assert no error, `lastCall(mock)` equals the key, `mock.Envs()[0]` equals `[]string{"APP_ACCT=a1"}`.
  - `TestHandleComposeService_InvalidEnvName`: `Action: "stop"`, `Env: {"A=B": "x"}` → error `env name "A=B" is invalid`, no calls.
- Change: add fields to `composeServiceArgs`; update `handleComposeService` (LLD §4); update Description.
- Done when: new tests and all existing `TestHandleComposeService_*` pass unchanged.

## Task 5 — Docs
- Files: `README.md`, `CLAUDE.md`. Exact text in LLD §8.
- Done when: docs match LLD §8 and the code; `TestToolsList_Required` passes with its table unchanged.

## Task 6 — Verify script and VERIFY.md
- Files: new `verify/50_check.sh` (executable), `docs/features/50-compose-files-env/VERIFY.md`
- `verify/50_check.sh` runs: `go test ./docker ./tools -run 'TestCLIExec|TestMockExecCombinedEnv|TestComposeEnv|TestComposeFileArgs|TestHandleComposeUp|TestHandleComposeDown|TestHandleComposeService|TestToolsList_Required' -v`; exits 0 on pass, non-zero on fail.
- What the verifier checks: SRS AC-1 to AC-8 — `-f` pairs right after `-p <project>`, relative paths joined to the working dir, absolute kept, order kept; env sorted, passed via `ExecCombinedEnv`, inherited env kept, overrides win; invalid env name stops before any docker call; env values not in result text; existing keys unchanged; docs match code.
- Optional short real check (verifier): a throwaway project in a temp dir, project name `omcp-verify-50-<n>`, one service `image: alpine:3.20`, `pull_policy: never`, a label `${OMCP_V50_VAL}`; call `compose_up` with `files` (relative) and `env`, check the label value with `docker ps --format`, then `compose_down` with the same `files`/`env`; confirm nothing named `omcp-verify-50-*` is left. No user projects.
- Done when: `verify/50_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
