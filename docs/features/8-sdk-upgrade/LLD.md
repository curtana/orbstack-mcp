# LLD — #8 MCP Go SDK 올리기 (v1.3.1 → v1.8.0)

새 도구, args 구조체, docker 인자는 없다. 바뀌는 파일과 테스트만 적는다.

## 1. 의존성
```sh
go get github.com/modelcontextprotocol/go-sdk@v1.8.0
go mod tidy
```
- 결과 `go.mod`(2026-12-01 scratch 복사본에서 확인):
  - `require github.com/modelcontextprotocol/go-sdk v1.8.0`
  - indirect: `github.com/google/jsonschema-go v0.4.3`, `github.com/segmentio/asm v1.1.3`, `github.com/segmentio/encoding v0.5.4`, `github.com/yosida95/uritemplate/v3 v3.0.2`, `golang.org/x/oauth2 v0.35.0`, `golang.org/x/sync v0.20.0`, `golang.org/x/sys v0.41.0`, `golang.org/x/time v0.15.0`
  - `go 1.25.0`는 그대로(SDK v1.8.0의 `go` 지시어도 1.25.0).
- indirect 버전은 `go mod tidy`가 정한다. 위와 다르면 `go.mod`를 손으로 맞추지 말고 그대로 둔다.

## 2. 바꾸지 않는 코드 (확인만)
| 파일 | 쓰는 SDK API | v1.8.0 |
|---|---|---|
| `main.go` | `mcp.NewServer(*Implementation, *ServerOptions)`, `(*Server).Run(ctx, Transport)`, `&mcp.StdioTransport{}` | 시그니처 같음. `StdioTransport`에 선택 필드 `MaxLineLength int`가 생김(0 = 16 MiB). 고치지 않는다 |
| `tools/*.go` 17개 도구 | `mcp.AddTool[In, Out](s, *Tool, ToolHandlerFor[In, Out])`, `ToolHandlerFor` = `func(ctx, *CallToolRequest, In) (*CallToolResult, Out, error)`, `CallToolResult{Content, IsError}`, `TextContent{Text}` | 같음 |
| `tools/register.go` | `RegisterAll(server *mcp.Server, exec, orb docker.Executor)` | 같음 |
| 테스트 헬퍼 | `mcp.NewInMemoryTransports()`, `(*Server).Connect(ctx, t, nil)`, `(*Client).Connect(ctx, t, *ClientSessionOptions)`, `ListTools`, `CallTool` | 같음. 클라이언트 기본 버전이 `2026-07-28`이 되어 in-memory 테스트는 `server/discover` 경로로 붙는다(그래도 통과) |

`mcp.NewServer`에 `ServerOptions`를 넘기지 않는다(`nil` 그대로). `MCPGODEBUG`, `SupportedProtocolVersions`, `MaxLineLength`를 설정하지 않는다.

## 3. 테스트 (`tools/schema_test.go`)

### 3.1 헬퍼
기존 두 헬퍼의 시그니처와 동작은 그대로 두고, 버전을 고르는 헬퍼를 하나 더한다. `connectTestClientWithOrb`는 이것을 `""`로 부른다.
```go
// connectTestClientVersion connects an in-memory client that requests the given
// protocol version ("" = SDK default, which is 2026-07-28 in v1.8.0).
func connectTestClientVersion(t *testing.T, mock, orb *docker.Mock, version string) *mcp.ClientSession
```
- 몸통은 지금 `connectTestClientWithOrb`와 같고, 클라이언트 `Connect`의 세 번째 인자만 `&mcp.ClientSessionOptions{ProtocolVersion: version}`이다.
- `connectTestClientWithOrb(t, mock, orb)`는 `return connectTestClientVersion(t, mock, orb, "")`가 된다.

### 3.2 `TestCallTool_MissingRequiredKeyIsError`
- `mock := docker.NewMock()`(등록 없음), `session := connectTestClient(t, mock)`.
- 경우(표 기반):

| 도구 | 인자 | 결과 텍스트에 들어갈 것 |
|---|---|---|
| `get_logs` | `{}` | `missing properties: ["container"]` |
| `compose_service` | `{"project":"p","service":"s"}` | `missing properties: ["action"]` |

- 단언(경우마다): `CallTool`의 `err == nil`, `res.IsError == true`, `res.Content[0]`이 `*mcp.TextContent`이고 텍스트에 위 문자열이 들어 있음. 모든 경우 뒤 `len(mock.Calls()) == 0`.
- 지금 코드(v1.3.1)에서는 `CallTool`이 `invalid params` 오류를 돌려줘 실패한다.

### 3.3 `TestProtocolVersions_ListTools`
- 버전 `2025-06-18`, `2025-11-25`, `2026-07-28` 각각(`t.Run(version, …)`):
  - `session := connectTestClientVersion(t, docker.NewMock(), docker.NewMock(), version)`
  - `session.InitializeResult().ProtocolVersion == version`
  - `session.ListTools(ctx, nil)`의 `len(res.Tools) == 17`
- 지금 코드(v1.3.1)에서는 `mcp.ClientSessionOptions`에 `ProtocolVersion` 필드가 없어 컴파일되지 않는다. 그래서 의존성 변경과 같은 커밋에 넣는다(WORK_ORDER Task 1).

### 3.4 기존 테스트
고치지 않는다. 모두 그대로 통과해야 한다(scratch에서 v1.8.0으로 `go test ./...` 통과 확인). 특히 `TestToolsList_Required`(17개, `required`), `TestCallTool_OptionalArgsOmitted`, `TestCallTool_OrbstackStatus`, `TestCallTool_ContainerInspectMasksByDefault`.

## 4. 오류 처리 (바뀐 것만)
| 경우 | v1.3.1 | v1.8.0 |
|---|---|---|
| 필수 키 없음 | JSON-RPC `-32602`, `invalid params: validating "arguments": validating root: required: missing properties: [...]` | `CallToolResult{IsError: true}`, 텍스트 `validating "arguments": validating root: required: missing properties: [...]` |
| 인자 타입 틀림(예: `show_env_values: "true"`) | JSON-RPC `-32602` | `IsError: true`, 텍스트 `validating "arguments": …` |
| 필수 값 `""` | 핸들러 오류 → `IsError: true` | 같음 |
| docker 실패 등 핸들러 오류 | 래퍼 → `IsError: true`, `err.Error()` | 같음 |
| 없는 도구 이름 | JSON-RPC 오류 | 같음(프로토콜 오류) |

위 두 줄은 핸들러와 docker를 부르지 않는다. 나머지는 지금과 같다.

## 5. 문서
- `CLAUDE.md` "Key Design Decisions"에 한 줄 더한다(개발팀, WORK_ORDER Task 2):
  `- **Input validation errors are tool results**: since go-sdk v1.5.0 a missing required key or a wrong argument type returns `IsError: true` with the SDK's `validating "arguments": …` text (not JSON-RPC -32602); empty required values are rejected by the handlers with their own message`
- `docs/features/1-schema-required/VERIFY.md` "살펴볼 조건"의 `-32602` 줄 끝에 ` → #8(SDK v1.8.0)부터는 `IsError` 결과(텍스트 `validating "arguments": …`).`를 덧붙인다(개발팀, VERIFY.md는 개발팀 문서).
- #1의 SRS·HLD·LLD·QUESTIONS는 설계팀이 이 설계 커밋에서 같은 내용의 메모를 덧붙였다. `reviews/`는 기록이라 고치지 않는다.
- README에는 SDK 버전이나 `-32602`가 없으므로 고치지 않는다.

## 6. 검증 계획
### 6.1 전체 확인
`test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

### 6.2 `verify/8_check.sh`
```sh
#!/bin/sh
# #8 SDK v1.8.0: go.mod 버전, 새 동작 테스트, 기존 SDK 경유 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
grep -q '^require github.com/modelcontextprotocol/go-sdk v1.8.0$' go.mod
go test ./tools -run 'TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault' -v
```

### 6.3 stdio 짧은 실제 확인 (개발팀이 하고 VERIFY.md에 결과를 적는다. 검증팀이 다시 한다)
기능 브랜치에서 `go build -o <임시 폴더>/orbstack-mcp .`로 만든 바이너리로 한다. 운영 바이너리는 바꾸지 않는다. `list_containers`(`docker ps -a`)와 `orbstack_status`(`orbctl status`·`version`·`list`, `docker system df`)는 읽기만 한다. 출력은 터미널에서만 보고 문서에는 개수·`isError`·프로토콜 버전만 적는다(컨테이너 이름을 옮기지 않는다).

(a) 예전 방식 두 버전:
```sh
B=<임시 폴더>/orbstack-mcp
for v in 2025-06-18 2025-11-25; do
  { printf '%s\n' \
    "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{\"protocolVersion\":\"$v\",\"capabilities\":{},\"clientInfo\":{\"name\":\"check\",\"version\":\"0\"}}}" \
    '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
    '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
    '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_containers","arguments":{}}}' \
    '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"orbstack_status","arguments":{}}}' \
    '{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_logs","arguments":{}}}'; sleep 3; } \
  | "$B" 2>/dev/null | python3 -c '
import json,sys
for m in map(json.loads, sys.stdin):
    r = m.get("result", {}); i = m.get("id")
    if i == 1: print("protocolVersion", r.get("protocolVersion"))
    if i == 2: print("tools", len(r["tools"]))
    if i in (3, 4, 5): print(i, "isError", r.get("isError", False), "error", m.get("error"), r["content"][0]["text"][:120] if i == 5 else "")'
done
```
기대: `protocolVersion`이 보낸 값과 같음, `tools 17`, id 3·4 `isError False`(OrbStack이 돌고 있을 때), id 5 `isError True`와 `missing properties: ["container"]`.

(b) 새 방식 `2026-07-28`:
```sh
META='"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{},"io.modelcontextprotocol/clientInfo":{"name":"check","version":"0"}}'
{ printf '%s\n' \
  "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"server/discover\",\"params\":{$META}}" \
  "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/list\",\"params\":{$META}}" \
  "{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"tools/call\",\"params\":{$META,\"name\":\"orbstack_status\",\"arguments\":{}}}"; sleep 3; } \
| "$B" 2>/dev/null | python3 -c '
import json,sys
for m in map(json.loads, sys.stdin):
    r = m.get("result", {}); i = m.get("id")
    if i == 1: print("supportedVersions", r.get("supportedVersions"))
    if i == 2: print("tools", len(r["tools"]))
    if i == 3: print("isError", r.get("isError", False), "error", m.get("error"))'
```
기대: `supportedVersions`에 `2026-07-28`과 `2025-11-25`가 있음, `tools 17`, `isError False`.

### 6.4 운영 확인 (이 브랜치 밖)
릴리스 때 배포팀이 운영 바이너리를 바꾸고 TEAMS.md "짧은 실제 확인"을 한다. 그 뒤 사용자가 Claude Code(`/mcp`)와 Claude 데스크톱(앱 재시작)에서 다시 연결해 도구 17개가 보이고 읽기 도구 하나가 호출되는지 보는 단계는 **PM이 맡는다**. 되돌리기는 이전 태그로 같은 `go build -o ~/.local/bin/orbstack-mcp .`이다.
