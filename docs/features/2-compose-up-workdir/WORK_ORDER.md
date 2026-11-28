# WORK ORDER — #2 compose_up always fails after compose_down

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Do not touch `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, `composeDownArgs`, or output formats. Do not run `compose up`/`down` against any real project.

## Task 1 — `working_dir` for compose_up (red → green)
- Files: `tools/compose_up_down_test.go`, `tools/compose_up_down.go`
- Test first: `TestHandleComposeUp_WorkingDir`
  - Register only `mock.On("compose --project-directory /home/user/myproject -p myproject up -d web", "Creating myproject-web-1 ... done\n", nil)`.
  - Call `handleComposeUp` with `composeUpArgs{Project: "myproject", WorkingDir: "/home/user/myproject", Services: []string{"web"}}`.
  - Assert: no error; result contains `started` and `/home/user/myproject`; `len(mock.Calls()) == 1` and `strings.Join(mock.Calls()[0], " ")` equals the registered key (no `ps`/`inspect` call).
- Change: add `WorkingDir string \`json:"working_dir,omitempty" ...\`` to `composeUpArgs` (exact tag in LLD §1); in `handleComposeUp` use `args.WorkingDir` when non-empty, otherwise call `discoverWorkDir` as today (LLD §3).
- Done when: the new test passes and all existing `TestHandleComposeUp_*` / `TestHandleComposeDown_*` tests pass unchanged.

## Task 2 — "no containers" error text
- Files: `tools/compose_up_down_test.go`, `tools/compose_up_down.go`
- Tests first (extend existing tests, keep their current assertions):
  - `TestHandleComposeUp_ProjectNotFound`: also assert the message contains `working_dir` and `errors.Is(err, errNoProjectContainers)` is true.
  - `TestHandleComposeDown_ProjectNotFound`: also assert the message does NOT contain `working_dir`.
- Change: add `var errNoProjectContainers = errors.New("no containers found")`; `discoverWorkDir` returns `fmt.Errorf("%w for project %q: cannot determine working directory", errNoProjectContainers, project)` when `ps` output is empty; `handleComposeUp` wraps that error with `; pass working_dir (absolute path of the directory containing the compose file) to start it` (LLD §2–§4). Other `discoverWorkDir` branches unchanged.
- Done when: both tests pass.

## Task 3 — Tool description and docs
- Files: `tools/compose_up_down.go` (compose_up `Description`, LLD §5), `README.md` line for `compose_up`, `CLAUDE.md` "Compose project discovery" line (exact text in LLD §7).
- Done when: texts match LLD; `TestToolsList_Required` still passes with its table unchanged (`compose_up` → `project`).

## Task 4 — Verify script and VERIFY.md
- Files: new `verify/2_check.sh` (executable), `docs/features/2-compose-up-workdir/VERIFY.md`
- `verify/2_check.sh` runs: `go test ./tools -run 'TestHandleComposeUp|TestHandleComposeDown|TestToolsList_Required' -v`; exit 0 on pass, non-zero on fail.
- What the verifier checks: AC-1 to AC-5 in SRS.md, mainly that with `working_dir` only the single `compose ... up -d` call is made, and that without it the existing discovery calls are unchanged.
- Done when: `verify/2_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
