# LLD — #31 MCP Go SDK 올리기 (v1.8.0 → v1.9.0)

새 도구, args 구조체, docker 인자, 함수 시그니처는 없다. 바뀌는 파일만 적는다.

## 1. 의존성
```sh
go get github.com/modelcontextprotocol/go-sdk@v1.9.0
go mod tidy
```
- 결과(2026-12-07 scratch 복사본에서 확인):
  - `go.mod`: `require github.com/modelcontextprotocol/go-sdk v1.9.0` 한 줄만 바뀐다. indirect 8개와 `go 1.25.0`은 그대로다.
  - `go.sum`: `github.com/modelcontextprotocol/go-sdk v1.8.0` 두 줄이 `v1.9.0` 두 줄로 바뀐다.
- `go mod tidy` 결과가 위와 다르면 손으로 맞추지 말고 그대로 두고 VERIFY.md에 적는다.

## 2. 바꾸지 않는 코드
| 파일 | v1.9.0에서 |
|---|---|
| `main.go` | `mcp.NewServer(*Implementation, *ServerOptions)`, `(*Server).Run`, `&mcp.StdioTransport{}` 시그니처 같음. `ServerOptions`는 `nil` 그대로 |
| `tools/*.go` | `mcp.AddTool`, `ToolHandlerFor[In, Out]`, `CallToolResult`, `TextContent` 같음. 핸들러 오류 `return nil, nil, err` → SDK `SetError`(HLD "핸들러 오류 감싸기") |
| `tools/*_test.go` | 고치지 않는다. `connectTestClientVersion`의 주석 "(SDK default, which is 2026-07-28 in v1.8.0)"도 v1.9.0에서 여전히 `2026-07-28`이라 그대로 둔다 |
| `docker/` | SDK와 무관 |

`MCPGODEBUG`, `SupportedProtocolVersions`, `MaxLineLength`를 설정하지 않는다.

## 3. 오류 처리 (v1.8.0 → v1.9.0)
| 경우 | v1.8.0 | v1.9.0 |
|---|---|---|
| 핸들러 오류(빈 필수 값, docker 실패) | `IsError: true`, 텍스트 `err.Error()` 하나 | 같음 |
| 필수 키 없음·타입 틀림·`arguments: null` | `IsError: true`, `validating "arguments": …` | 같음 |
| 없는 도구 이름 | JSON-RPC `-32602` `unknown tool "…"` | 같음 |
| `initialize` 전 요청(예전 방식 세션) | JSON-RPC 코드 `0` | JSON-RPC `-32600`, 메시지 같음 |

## 4. 문서
- `README.md`, `CLAUDE.md`: 고치지 않는다. 둘 다 SDK 판을 적지 않고(README 5행·`CLAUDE.md` 7행은 SDK 링크만), `CLAUDE.md`의 "since go-sdk v1.5.0 …"(Key Design Decisions)과 오류 감싸기 설명은 v1.9.0에서도 맞다.
- `docs/features/8-sdk-upgrade/QUESTIONS.md` 1번 답 끝: 설계팀이 이 설계 커밋에서 "→ #31에서 v1.9.0(정식판 2026-11-30, …)으로 올림." 메모를 붙였다(#8의 날짜 2026-11-17은 pre.1 기준이라는 것도 함께 적었다). #8의 SRS·HLD·LLD는 그때의 기록이라 고치지 않는다.
- `docs/features/8-sdk-upgrade/VERIFY.md` 8행(`verify/8_check.sh`가 `v1.8.0` 줄을 확인한다는 줄) 끝에 개발팀이 ` → #31부터 이 줄 확인은 빠졌다. 판 확인은 verify/31_check.sh가 한다.`를 덧붙인다(VERIFY.md는 개발팀 문서).
- `docs/HANDOFF.md`·`docs/handoff/`·`docs/releases/`: 배포팀 몫이라 고치지 않는다.

## 5. 검증 계획
### 5.1 전체 확인
`test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

### 5.2 `verify/8_check.sh` 고치기
5행 `grep -q '^require github.com/modelcontextprotocol/go-sdk v1.8.0$' go.mod`를 지운다. 2행 주석은 `# #8 SDK v1.8.0: 새 동작 테스트와 기존 SDK 경유 테스트를 실행한다(판 확인은 #31부터 verify/31_check.sh).`로 바꾼다. 나머지(테스트 실행, `--- PASS` 확인)는 그대로다.

### 5.3 `verify/31_check.sh` (새로, 실행 권한)
```sh
#!/bin/sh
# #31 SDK v1.9.0: go.mod 판과 SDK 경유 테스트(핸들러 오류, 키 없음, 프로토콜 버전, 스키마)를 확인한다.
set -eu
cd "$(dirname "$0")/.."
grep -q '^require github.com/modelcontextprotocol/go-sdk v1.9.0$' go.mod
out=$(go test ./tools -v -run 'TestCallTool_HandlerErrorIsError|TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required')
echo "$out"
# go test -run은 맞는 테스트가 없어도 ok로 끝나므로 PASS 줄을 본다.
for name in TestCallTool_HandlerErrorIsError TestCallTool_MissingRequiredKeyIsError TestProtocolVersions_ListTools TestToolsList_Required; do
  echo "$out" | grep -q -- "--- PASS: $name " || { echo "missing PASS: $name" >&2; exit 1; }
done
```

### 5.4 stdio 짧은 실제 확인 (개발팀이 하고 VERIFY.md에 적는다. 검증팀이 다시 한다)
기능 브랜치에서 `go build -o <임시 폴더>/orbstack-mcp .`로 만든 바이너리로 한다. 운영 바이너리는 바꾸지 않는다. 아래 호출은 모두 docker 전에 끝나므로 **Docker를 부르지 않는다**.

(a) 예전 방식:
```sh
B=<임시 폴더>/orbstack-mcp
for v in 2025-06-18 2025-11-25; do
  { printf '%s\n' \
    "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"$v\",\"capabilities\":{},\"clientInfo\":{\"name\":\"check\",\"version\":\"0\"}}}" \
    '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
    '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
    '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_logs","arguments":{"container":""}}}' \
    '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_logs","arguments":{}}}'; sleep 1; } \
  | "$B" 2>/dev/null | python3 -c '
import json,sys
for m in map(json.loads, sys.stdin):
    r = m.get("result", {}); i = m.get("id")
    if i == 1: print("protocolVersion", r.get("protocolVersion"))
    if i == 2: print("tools", len(r["tools"]))
    if i in (3, 4): print(i, "isError", r.get("isError", False), "error", m.get("error"), r["content"][0]["text"][:100])'
done
```
기대: `protocolVersion`이 보낸 값, `tools 17`, id 3 `isError True` `container name or ID is required`, id 4 `isError True` `missing properties: ["container"]`, 두 줄 모두 `error None`.

(b) 새 방식 `2026-07-28`:
```sh
META='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"check","version":"0"}}'
{ printf '%s\n' \
  "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"server/discover\",\"params\":{$META}}" \
  "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\",\"params\":{$META}}"; sleep 1; } \
| "$B" 2>/dev/null | python3 -c '
import json,sys
for m in map(json.loads, sys.stdin):
    r = m.get("result", {}); i = m.get("id")
    if i == 1: print("supportedVersions", r.get("supportedVersions"))
    if i == 2: print("tools", len(r["tools"]))'
```
기대: `supportedVersions`에 `2026-07-28`과 `2025-11-25`가 있음, `tools 17`.

### 5.5 운영 확인 (이 브랜치 밖)
릴리스(v0.5.0) 때 배포팀이 TEAMS.md "배포"대로 버전 파일과 링크를 바꾸고 "짧은 실제 확인"을 한다. 사용자가 Claude Code(`/mcp`)와 Claude 데스크톱(앱 재시작)에서 다시 연결해 도구 17개를 보는 확인은 PM이 맡는다.
