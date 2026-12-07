# WORK ORDER — #31 MCP Go SDK upgrade (v1.8.0 → v1.9.0)

Read SRS.md, HLD.md, LLD.md first. Exact commands and script text are in the LLD section given per task.

Do not touch: `main.go`, `docker/`, any `tools/*.go` file, any `tools/*_test.go` file, `README.md`, `CLAUDE.md`, `docs/HANDOFF.md`, `docs/handoff/`, `docs/releases/`. Do not set `ServerOptions`, `MCPGODEBUG`, `SupportedProtocolVersions` or `StdioTransport.MaxLineLength`. Do not add tests, checks, retries or other behavior. Do not replace the production binary `~/.local/bin/orbstack-mcp`. The stdio check makes no Docker call (both `tools/call` requests fail before docker runs).

## Task 1 — Bump the SDK
- Files: `go.mod`, `go.sum`.
- Tests first: no new test. The existing tests already pin the behavior that must not change (HLD "Tests"): `TestCallTool_HandlerErrorIsError`, `TestCallTool_MissingRequiredKeyIsError`, `TestProtocolVersions_ListTools` (subtests `2025-06-18`, `2025-11-25`, `2026-07-28`), `TestToolsList_Required`. They use `docker.NewMock()` with no `mock.On(...)` registrations and must still pass unchanged. Run them on v1.8.0 first to record the baseline.
- Change: `go get github.com/modelcontextprotocol/go-sdk@v1.9.0 && go mod tidy` (LLD §1). No other code change.
- Done when: `go.mod` has `require github.com/modelcontextprotocol/go-sdk v1.9.0` and `go 1.25.0`, indirect requirements unchanged; `go.sum` changes only the two go-sdk lines; full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`.

## Task 2 — Verify scripts
- Files: `verify/8_check.sh`, new `verify/31_check.sh` (executable).
- `verify/8_check.sh` (LLD §5.2): delete the line `grep -q '^require github.com/modelcontextprotocol/go-sdk v1.8.0$' go.mod` and replace the comment on line 2 with the text in LLD §5.2. Keep everything else.
- `verify/31_check.sh` (LLD §5.3), exactly as given. It must:
  - fail unless `go.mod` contains the line `require github.com/modelcontextprotocol/go-sdk v1.9.0`;
  - run `go test ./tools -v -run 'TestCallTool_HandlerErrorIsError|TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required'`;
  - fail unless each of the four tests prints `--- PASS: <name> `;
  - exit 0 on pass, non-zero on failure.
- Done when: `verify/31_check.sh`, `verify/8_check.sh`, `verify/1_check.sh`, `verify/2_check.sh`, `verify/3_check.sh`, `verify/15_check.sh` and `verify/22_check.sh` all exit 0.

## Task 3 — Stdio check and documents
- Files: new `docs/features/31-sdk-v1.9.0/VERIFY.md`, `docs/features/8-sdk-upgrade/VERIFY.md`.
- Stdio check (LLD §5.4): build `go build -o <temp dir>/orbstack-mcp .` from the feature branch and run scripts (a) and (b). Expected:
  - (a) for `2025-06-18` and `2025-11-25`: `protocolVersion` equals the sent value; `tools 17`; id 3 (`get_logs {"container":""}`, handler error) `isError True` with `container name or ID is required`; id 4 (`get_logs {}`, missing key) `isError True` with `missing properties: ["container"]`; both with `error None`.
  - (b) `server/discover` `supportedVersions` includes `2026-07-28` and `2025-11-25`; `tools 17`.
- `docs/features/8-sdk-upgrade/VERIFY.md`: append the #31 note from LLD §4 to line 8. Do not edit `docs/features/8-sdk-upgrade/reviews/`.
- VERIFY.md (#31): how to run `verify/31_check.sh` and the full check; the `go.mod`/`go.sum` diff summary; the stdio results (versions, counts, `isError`, the two error texts only); a line that the user reconnect check in Claude Code and Claude Desktop happens after the v0.5.0 release and is owned by the PM.
- Done when: VERIFY.md records (a) and (b) as expected; `grep -n '#31' docs/features/8-sdk-upgrade/VERIFY.md` prints one line; full check passes.

## What `verify/31_check.sh` confirms
- The SDK is pinned to v1.9.0 in `go.mod`.
- A handler error from each of the 17 tools reaches the client as an `IsError` result whose only content is the error text (the #22 path through the SDK's `SetError`).
- A missing required key or a wrong argument type returns an `IsError` result with the SDK's `validating "arguments"` text and never calls docker.
- Clients requesting `2025-06-18`, `2025-11-25` and `2026-07-28` connect at that version and see 17 tools.
- The `tools/list` schema still marks the required fields.
