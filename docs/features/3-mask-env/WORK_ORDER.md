# WORK ORDER — #3 container_inspect sends env values verbatim to the LLM

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then change code. Do not touch `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, other tools, the docker args (`inspect <container>`), or the `ports`/`volumes`/`network` output. Keep the shared fixture `inspectJSON` and the mock key `inspect mycontainer` unchanged. Real Docker checks only with a throwaway container (`docker run --rm --pull never --name omcp-verify-3-… alpine:latest …`), removed afterwards.

## Task 1 — Mask helper
- Files: `tools/container_inspect_test.go`, `tools/container_inspect.go`
- Test first: `TestMaskEnvEntry` (table): `DB_PASSWORD=s3cret`→`DB_PASSWORD=***`, `EMPTY=`→`EMPTY=***`, `OPTS=a=b`→`OPTS=***`, `NOEQ`→`NOEQ`.
- Change: add `envMask`, `maskEnvEntry` (split at the first `=` with `strings.Cut`), `maskEnvList` (copy; string entries masked, others kept) — LLD §2.
- Done when: the test passes.

## Task 2 — `show_env_values` arg and env section
- Files: `tools/container_inspect_test.go`, `tools/container_inspect.go`
- Tests first (all with `mock.On("inspect mycontainer", inspectJSON, nil)`):
  - Change `TestHandleContainerInspect_EnvSection`: default args `{Container: "mycontainer", Section: "env"}`; assert result contains `Environment Variables:`, `NGINX_VERSION=***`, `MY_VAR=***`, `PATH=***` and does NOT contain `1.25.0`, `hello`, `/usr/local/sbin`.
  - New `TestHandleContainerInspect_EnvSectionShowValues`: `{Container: "mycontainer", Section: "env", ShowEnvValues: true}`; assert contains `NGINX_VERSION=1.25.0` and `MY_VAR=hello`.
- Change: add `ShowEnvValues bool` with the exact tag in LLD §1; `formatEnvSection(data, showValues bool)` masks each entry unless `showValues` (LLD §3).
- Done when: both tests pass; ports/volumes/not-found/empty-container tests pass unchanged.

## Task 3 — all section (and default section)
- Files: `tools/container_inspect_test.go`, `tools/container_inspect.go`
- Tests first:
  - Change `TestHandleContainerInspect_AllSection`: assert contains `abc123`, `NGINX_VERSION=***`, `"MY_VAR=***"`, `/host/data`; does NOT contain `1.25.0`, `hello`, `/usr/local/sbin`.
  - New `TestHandleContainerInspect_AllSectionShowValues`: `{Section: "all", ShowEnvValues: true}`; contains `NGINX_VERSION=1.25.0` and `MY_VAR=hello`.
  - Change `TestHandleContainerInspect_DefaultSection`: `Section: ""` also contains `MY_VAR=***` and not `hello`.
- Change: `formatAllSection(inspectData []map[string]any, showValues bool)` masks each element's `Config.Env` via `maskEnvList` unless `showValues`, then `json.MarshalIndent(inspectData, "", "  ")`; on marshal error return `failed to format inspect JSON: %w` (never fall back to the raw JSON). Handler passes the already parsed `inspectData` (LLD §4).
- Done when: the three tests pass.

## Task 4 — MCP-level default, tool description and docs
- Files: `tools/container_inspect_test.go`, `tools/container_inspect.go` (`Description`, LLD §5), `README.md` line 94, `CLAUDE.md` Key Design Decisions (exact text in LLD §8).
- Test first: `TestCallTool_ContainerInspectMasksByDefault`: `mock.On("inspect mycontainer", inspectJSON, nil)`, `session := connectTestClient(t, mock)`, `CallTool` `container_inspect` with `{"container": "mycontainer", "section": "env"}`; assert no error, `IsError` false, the first `*mcp.TextContent` contains `MY_VAR=***` and not `hello`.
- Done when: the test passes; texts match LLD; `TestToolsList_Required` and `TestCallTool_OptionalArgsOmitted` pass with `tools/schema_test.go` unchanged (`container_inspect` → `container`).

## Task 5 — Verify script and VERIFY.md
- Files: new `verify/3_check.sh` (executable), `docs/features/3-mask-env/VERIFY.md`
- `verify/3_check.sh` runs: `go test ./tools -run 'TestMaskEnvEntry|TestHandleContainerInspect|TestCallTool_ContainerInspectMasksByDefault|TestToolsList_Required|TestCallTool_OptionalArgsOmitted' -v`; exit 0 on pass, non-zero on fail.
- What the verifier checks: SRS AC-1 to AC-5, mainly that with default args no `Config.Env` value appears in `env`, `all`, or omitted-section output, that `show_env_values: true` gives today's output, and that `container_inspect` still requires only `container`.
- Done when: `verify/3_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
