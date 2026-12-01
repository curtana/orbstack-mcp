# WORK ORDER — #8 MCP Go SDK upgrade (v1.3.1 → v1.8.0)

Read SRS.md, HLD.md, LLD.md first. Exact names, messages and commands are in the LLD section given per task.

Do not touch: `main.go`, `docker/`, any `tools/*.go` tool file or its handler/wrapper (the per-tool `IsError` wrappers stay; removing them is out of scope), any existing test function, `README.md`. Do not set `ServerOptions`, `MCPGODEBUG`, `SupportedProtocolVersions` or `StdioTransport.MaxLineLength`. Do not add checks, retries or other behavior. Do not replace the production binary `~/.local/bin/orbstack-mcp`. The stdio check calls only the read-only tools `list_containers`, `orbstack_status` and an argument-less `get_logs`; do not call any state-changing tool.

## Task 1 — Bump the SDK and pin the new behavior with tests
- Files: `go.mod`, `go.sum`, `tools/schema_test.go`.
- Tests first (LLD §3), in `tools/schema_test.go`:
  - Helper `connectTestClientVersion(t *testing.T, mock, orb *docker.Mock, version string) *mcp.ClientSession`: same body as the current `connectTestClientWithOrb`, but the client connects with `&mcp.ClientSessionOptions{ProtocolVersion: version}`. `connectTestClientWithOrb(t, mock, orb)` becomes `return connectTestClientVersion(t, mock, orb, "")`. `connectTestClient` is unchanged.
  - `TestCallTool_MissingRequiredKeyIsError`: `mock := docker.NewMock()` with no `mock.On(...)` registrations; `session := connectTestClient(t, mock)`. Table:
    - `get_logs` with `map[string]any{}` → text contains `missing properties: ["container"]`
    - `compose_service` with `map[string]any{"project": "p", "service": "s"}` → text contains `missing properties: ["action"]`

    For each: `CallTool` returns `err == nil`, `res.IsError == true`, `res.Content[0]` is `*mcp.TextContent` containing the text above. After the loop: `len(mock.Calls()) == 0`.
  - `TestProtocolVersions_ListTools`: for each of `"2025-06-18"`, `"2025-11-25"`, `"2026-07-28"` in a `t.Run(version, ...)`: `session := connectTestClientVersion(t, docker.NewMock(), docker.NewMock(), version)`; assert `session.InitializeResult().ProtocolVersion == version` and `len(ListTools(ctx, nil).Tools) == 17`.
- Red: `TestCallTool_MissingRequiredKeyIsError` fails on v1.3.1 (`CallTool` returns an `invalid params` error). `TestProtocolVersions_ListTools` does not compile on v1.3.1 (`ClientSessionOptions` has no `ProtocolVersion`), so commit red and green together and say so in VERIFY.md (as in #1 and #15).
- Change: `go get github.com/modelcontextprotocol/go-sdk@v1.8.0 && go mod tidy` (LLD §1). No other code change.
- Done when: `go.mod` requires `github.com/modelcontextprotocol/go-sdk v1.8.0` and `go 1.25.0`; the two new tests and all existing tests pass; full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`.

## Task 2 — Documents
- Files: `CLAUDE.md`, `docs/features/1-schema-required/VERIFY.md`.
- Change (exact text in LLD §5):
  - `CLAUDE.md` "Key Design Decisions": add the "Input validation errors are tool results" bullet.
  - `docs/features/1-schema-required/VERIFY.md`: append the #8 note to the `-32602` line under "살펴볼 조건". Do not edit `docs/features/1-schema-required/reviews/`.
- Test: none (docs only).
- Done when: `grep -n 'Input validation errors are tool results' CLAUDE.md` and `grep -n '#8' docs/features/1-schema-required/VERIFY.md` each print one line.

## Task 3 — Verify script, stdio check, VERIFY.md
- Files: new `verify/8_check.sh` (executable), new `docs/features/8-sdk-upgrade/VERIFY.md`.
- `verify/8_check.sh` is the script in LLD §6.2. It must:
  - fail unless `go.mod` contains the line `require github.com/modelcontextprotocol/go-sdk v1.8.0`;
  - run `go test ./tools -run 'TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault' -v`;
  - exit 0 on pass, non-zero on failure.
- Stdio check (LLD §6.3): build `go build -o <temp dir>/orbstack-mcp .` from the feature branch and run scripts (a) and (b). Expected:
  - (a) for `2025-06-18` and `2025-11-25`: `protocolVersion` equals the sent value; `tools 17`; ids 3 and 4 (`list_containers`, `orbstack_status`) `isError False` with no `error`; id 5 (`get_logs {}`) `isError True` with `missing properties: ["container"]`.
  - (b) `server/discover` `supportedVersions` includes `2026-07-28` and `2025-11-25`; `tools 17`; `orbstack_status` `isError False`.
- VERIFY.md: how to run `verify/8_check.sh` and the full check; the stdio results (counts, `isError`, protocol versions only — do not paste container names or other tool output); the red/green note from Task 1; a line that the user reconnect check in Claude Code and Claude Desktop happens after release and is owned by the PM.
- Done when: `verify/8_check.sh` exits 0; full check passes; VERIFY.md records (a) and (b) as expected.

## What `verify/8_check.sh` confirms
- The SDK is pinned to v1.8.0 in `go.mod`.
- A missing required key returns an `IsError` tool result with the SDK's `missing properties` text and never calls docker.
- Clients requesting `2025-06-18`, `2025-11-25` and `2026-07-28` all connect at that version and see 17 tools.
- The existing SDK-level tests (required fields, optional args, `orbstack_status`, env masking) still pass on v1.8.0.
