# WORK ORDER — #38 `build` option for compose_up and compose_service

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Do not touch `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, output formats, or the `stop`/`restart` branches. Do not run `compose up --build` against any real project. Do not add timeouts, retries or extra validation.

Mock fixtures below reuse the existing ones: discovery `ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject` → container `abc123`, `inspect … abc123` → `/home/user/myproject` (see `newComposeServiceMock` and `TestHandleComposeUp_ExistingProject`).

## Task 1 — `build` for compose_up
- Files: `tools/compose_up_down_test.go`, `tools/compose_up_down.go`
- Tests first:
  - `TestHandleComposeUp_Build`: register the discovery mocks and `mock.On("compose --project-directory /home/user/myproject -p myproject up -d --build", "Building web\nContainer myproject-web-1 Started\n", nil)`. Call with `composeUpArgs{Project: "myproject", Build: true}`. Assert no error; result contains `Compose project "myproject" started (workdir: /home/user/myproject)` and `Building web`; last call joined equals the key.
  - `TestHandleComposeUp_BuildWithServices`: register only `mock.On("compose --project-directory /srv/app -p myproject up -d --build web", "", nil)`. Call with `composeUpArgs{Project: "myproject", WorkingDir: "/srv/app", Services: []string{"web"}, Build: true}`. Assert no error; `len(mock.Calls()) == 1` and the call equals the key (`--build` before service names).
  - `TestHandleComposeUp_BuildFails`: register only `mock.On("compose --project-directory /srv/app -p myproject up -d --build", "", fmt.Errorf("failed to solve: exit code 1"))`. Call with `WorkingDir: "/srv/app", Build: true`. Assert error contains `compose up failed` and `failed to solve`.
- Change: add `Build` field (exact tag LLD §1); append `"--build"` after `"up", "-d"` and before services when `args.Build` (LLD §2); update `compose_up` Description (LLD §5).
- Done when: new tests pass; all existing `TestHandleComposeUp_*` / `TestHandleComposeDown_*` pass unchanged (their keys have no `--build`).

## Task 2 — `build` for compose_service up
- Files: `tools/compose_service_test.go`, `tools/compose_service.go`
- Tests first:
  - `TestHandleComposeService_UpBuild`: `mock := newComposeServiceMock()`; `mock.On("compose --project-directory /home/user/myproject -p myproject up -d --no-deps --build web", "Container myproject-web-1 Started\n", nil)`. Call with `composeServiceArgs{Project: "myproject", Service: "web", Action: "up", Build: true}`. Assert no error; result contains `up done (workdir: /home/user/myproject)`; `lastCall(mock)` equals the key.
  - `TestHandleComposeService_BuildIgnoredForStopRestart`: table over `{"stop", "compose --project-directory /srv/app -p myproject stop web"}` and `{"restart", "compose --project-directory /srv/app -p myproject restart --no-deps web"}`. For each, new `docker.NewMock()`, `mock.On(key, "", nil)`, call with `WorkingDir: "/srv/app", Build: true`. Assert no error and `lastCall(mock) == key` (no `--build`).
- Change: add `Build` field (exact tag LLD §1); in `case "up"` build `[]string{"up", "-d", "--no-deps"}`, append `"--build"` if `args.Build`, then `args.Service` (LLD §2); update `compose_service` Description (LLD §5).
- Done when: new tests pass; all existing `TestHandleComposeService_*` pass unchanged.

## Task 3 — Docs
- Files: `README.md` (tool tables for `compose_up` and `compose_service`, Arguments table rows), `CLAUDE.md` ("OrbStack and per-service control" line). Exact text in LLD §6.
- Done when: README and CLAUDE.md match LLD §6 and the code; `TestToolsList_Required` passes with its table unchanged (`build` is not required).

## Task 4 — Verify script and VERIFY.md
- Files: new `verify/38_check.sh` (executable), `docs/features/38-compose-build/VERIFY.md`
- `verify/38_check.sh` runs: `go test ./tools -run 'TestHandleComposeUp|TestHandleComposeDown|TestHandleComposeService|TestToolsList_Required' -v`; exits 0 on pass, non-zero on fail.
- What the verifier checks: AC-1 to AC-6 in SRS.md — `--build` appears only when `build: true` and (for compose_service) only with `action: up`, placed after `up -d` / `up -d --no-deps` and before service names; existing keys unchanged; docs match code.
- Done when: `verify/38_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
