# HLD — #8 MCP Go SDK 올리기 (v1.3.1 → v1.8.0)

## 구성 요소와 경계
구조(`main.go` → `tools/` → `docker/`)는 그대로다. 바뀌는 것은 `go.mod`·`go.sum`과 그 아래 SDK뿐이다.

| 위치 | 바뀌는가 | 까닭 |
|---|---|---|
| `go.mod`·`go.sum` | 바뀜 | go-sdk v1.8.0, 간접 의존성(`jsonschema-go` v0.4.3, `x/oauth2`, `x/sys`, 새로 `x/sync`·`x/time`) |
| `main.go` | 안 바뀜 | `mcp.NewServer(impl, nil)`, `server.Run(ctx, &mcp.StdioTransport{})`가 그대로 컴파일된다. `StdioTransport`에 선택 필드 `MaxLineLength`가 생겼고 0이면 기본 16 MiB 상한이다 |
| `tools/*.go` (도구 17개) | 안 바뀜 | `mcp.AddTool`, `ToolHandlerFor[In, Out]`, `CallToolResult`, `TextContent`의 시그니처가 같다 |
| `docker/` | 안 바뀜 | SDK와 무관 |
| `tools/schema_test.go` | 테스트 더함 | 새 동작을 고정하는 테스트 2개와 버전을 고르는 헬퍼 |
| 문서 | 고침 | #1 기능 문서, `CLAUDE.md` |

`tools/`는 도구 처리, `docker/`는 `Executor`로 docker CLI 실행이라는 경계는 그대로다.

## 데이터 흐름 (v1.8.0)
```
클라이언트 ─(stdio, 줄 단위 JSON)→ StdioTransport (한 줄 16 MiB 상한)
  ├ 예전 방식: initialize(protocolVersion ≤ 2025-11-25) → notifications/initialized → tools/list · tools/call
  └ 새 방식(2026-07-28): server/discover, 그 뒤 요청마다 _meta{protocolVersion, clientCapabilities, clientInfo}
       → tools/list · tools/call (initialize 없음)
tools/call → SDK: 스키마 검증 ─실패→ CallToolResult{IsError, "validating \"arguments\": …"} (핸들러 안 감)  ← v1.5.0부터
                └ 통과 → 각 도구 래퍼 → handleXxx → docker.Executor
                           └ 오류 → 래퍼가 CallToolResult{IsError, err.Error()} (지금과 같음)
```

## SDK 변화와 우리 판단 (v1.3.1 → v1.8.0, 소스·릴리스 노트·`docs/mcpgodebug.md`·`docs/rough_edges.md`로 확인)

### 입력 검증 실패 → `IsError` (v1.5.0, SDK PR #863)
- v1.3.1 `mcp/server.go`: 스키마 검증이나 인자 디코딩이 실패하면 `jsonrpc2.ErrInvalidParams`로 감싸 JSON-RPC `-32602`를 돌려줬다.
- v1.8.0 `mcp/server.go` `toolForErr`: 같은 실패를 `CallToolResult.SetError(…)`로 싸서 `IsError: true` 결과로 돌려준다. 텍스트는 v1.3.1 오류 메시지에서 앞머리 `invalid params: `만 빠진 것이다(`validating "arguments": validating root: required: missing properties: [...]`). 타입이 틀린 경우(`show_env_values: "true"` 등)도 같다.
- 되돌리는 `MCPGODEBUG` 옵션은 없다.
- 영향: 깨지는 테스트는 없다(지금 `-32602`를 단언하는 테스트가 없다. scratch 복사본에서 v1.8.0으로 올려 `go test ./...` 통과 확인). 문서만 바뀐다. #1의 받아들이는 조건("빈 값이면 `IsError`")과 오히려 더 맞는다. 키 없음과 빈 값이 모두 `IsError`가 되고, 스키마의 `required`는 그대로다.
- #1 QUESTIONS 1 (가)는 "SDK 동작을 그대로 둔다"는 결정이었다. SDK 동작이 바뀌었으므로 결정은 그대로 두고, 결과만 "키 없음도 `IsError`(SDK 메시지)"로 고쳐 적는다. 사용자에게 다시 물을 일이 아니다(QUESTIONS 3).

### 핸들러 오류
- v1.3.1과 v1.8.0 모두 핸들러가 일반 `error`를 돌려주면 `SetError`로 `IsError` 결과를 만든다. `*jsonrpc.Error`만 프로토콜 오류로 나간다.
- v1.6.0부터 `SetError`는 이미 있는 `Content`를 덮지 않는다. 우리 래퍼는 `SetError`를 쓰지 않고 `Content`와 `IsError`를 직접 채우므로 영향이 없다.
- 그래서 래퍼는 지금처럼 동작한다. 걷어내도 결과는 같지만 이번에는 하지 않는다(아래 "버린 방식").

### 프로토콜 (v1.7.0 상태 없음·`server/discover`·MRTR, v1.8.0 버전 제한)
- 지원 버전: `2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05`. v1.3.1의 네 버전은 모두 남는다.
- `initialize` 협상(`mcp/shared.go` `negotiatedVersion`): 클라이언트 버전이 목록에 있고 `2026-07-28`보다 앞이면 그대로 돌려준다. 아니면 `2025-11-25`를 돌려준다. 그래서 예전 클라이언트는 지금처럼 붙는다.
- `2026-07-28`은 `initialize`가 없다. 클라이언트가 `server/discover`를 먼저 부르고, 실패하면 SDK·클라이언트가 `initialize`로 내려간다. stdio 서버는 두 방식을 한 연결에서 받는다.
- MRTR(서버가 클라이언트에 elicitation·sampling·roots를 요청하는 방식의 변경), `subscriptions/listen`, roots·sampling·logging 폐기: 우리 도구는 셋 다 쓰지 않는다. 영향 없음.
- v1.8.0 `ServerOptions.SupportedProtocolVersions`: 좁힐 때만 쓰는 선택 옵션이다. 쓰지 않는다.
- v1.8.0 자원 고갈 방어: stdio 한 줄 16 MiB 상한, JSON 깊이 1000 제한. 우리 요청(도구 인자)은 작아서 영향 없다. 응답(도구 출력) 크기에는 상한이 없다.
- 운영 클라이언트: Claude Code와 Claude 데스크톱 번들에 `2025-11-25`·`2026-07-28` 상수가 있다. 어느 쪽을 보내도 v1.8.0이 받는다(scratch에서 stdio로 `2024-11-05`·`2025-06-18`·`2025-11-25`·`2026-07-28` 모두 확인, `tools/list` 17개). 실제 클라이언트 재연결 확인은 릴리스 뒤 PM 몫이다.

### MCPGODEBUG
쓰지 않는다. 지금 남아 있는 옵션을 하나씩 보면 다음과 같다.

| 옵션(도입) | 우리에게 |
|---|---|
| `customresnotfounderrcode`(1.7) | 리소스 없음. 무관 |
| `hintomitempty`(1.7) | `Tool.Annotations`를 쓰지 않아 `annotations` 자체가 나가지 않는다. 무관 |
| `allowsessionsinstateless`(1.7) | HTTP 전용. 무관 |
| `nomethodnotfoundcodeinerror`(1.7) | stdio에서 없는 메서드 응답에 `-32601`을 넣는다. 표준에 맞는 쪽이라 되돌릴 까닭이 없다 |
| `noprotocolerrorbody`(1.7) | HTTP 클라이언트 전용. 무관 |
| `nowrapinvalidparams`(1.7) | 파라미터 디코딩 실패를 `-32602`로 싼다. 표준 쪽이라 되돌리지 않는다 |
| `disablecompleteparamsvalidation`(1.7) | completion 없음. 무관 |
| `plaintextstatefulrejection`(1.8) | HTTP 전용. 무관 |
| `blockingcancelnotify`(1.8) | 클라이언트 쪽 취소 알림. 서버인 우리와 무관 |

운영 바이너리를 띄우는 설정(`~/.claude.json`, 데스크톱 설정)에도 `MCPGODEBUG`를 넣지 않는다.

### 그 밖에 출력에 보이는 변화
- `tools/list`와 `server/discover` 결과에 `ttlMs: 0`, `cacheScope: "public"`이 붙는다(v1.7.0, SEP-2549). 클라이언트에 해가 없다.
- v1.4.0부터 JSON에서 `<`·`>`·`&`를 `<` 등으로 바꾸지 않는다. 도구 텍스트 내용은 같고 인코딩만 다르다.

## 고른 방식
- **v1.8.0으로 한 번에 올리고 제품 코드는 그대로 둔다.** API가 호환되고 기존 테스트가 통과하므로 바꿀 까닭이 없다. 변화는 테스트 2개와 문서로 고정한다.
- **새 동작을 SDK 경유 테스트로 고정한다.** `connectTestClient` 계열 헬퍼로 실제 `CallTool`·`ListTools`를 부른다. 버전 테스트는 SDK v1.8.0에서 공개된 `ClientSessionOptions.ProtocolVersion`으로 클라이언트 버전을 고른다. 시험용 Docker나 별도 장치는 쓰지 않는다.
- **#1 문서는 지우지 않고 덧붙인다.** 당시 결정과 검증 기록은 그대로 두고, 바뀐 줄 옆에 "#8(SDK v1.8.0)부터" 메모를 단다. 검증 보고서(`reviews/`)는 기록이라 고치지 않는다.

## 버린 방식
- **각 도구의 오류 래퍼를 같이 걷어내기.** SDK가 일반 `error`를 같은 모양의 `IsError` 결과로 싸 주므로 걷어낼 수 있다. 하지만 도구 17개를 모두 건드리고, SDK 업그레이드와 섞이면 동작 변화의 원인을 가르기 어렵다. 따로 이슈로 한다(QUESTIONS 2).
- **`MCPGODEBUG`나 자체 검증으로 `-32602`를 되살리기.** #863에는 되돌리는 옵션이 없다. 직접 검증을 더하는 것은 덧붙이는 장치이고 #1의 조건과도 어긋난다.
- **`SupportedProtocolVersions`로 `2026-07-28`을 끄기.** 운영 클라이언트가 이미 이 버전을 알고, 끄면 클라이언트가 한 번 더 협상해야 한다. 켜 둔 채 두 방식 모두 짧은 실제 확인으로 본다.
- **v1.9.0으로 올리기.** 이슈가 v1.8.0을 정했다. v1.9.0(2026-11-17)도 우리 테스트와 stdio 확인을 통과했지만 고르는 것은 PM 몫이다(QUESTIONS 1).
