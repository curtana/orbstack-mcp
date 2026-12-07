# HLD — #31 MCP Go SDK 올리기 (v1.8.0 → v1.9.0)

## 구성 요소와 경계
구조(`main.go` → `tools/` → `docker/`)와 경계(`tools/`는 도구 처리, `docker/`는 `Executor`로 docker CLI 실행)는 그대로다. 바뀌는 것은 `go.mod`·`go.sum`과 검증 스크립트뿐이다.

| 위치 | 바뀌는가 | 까닭 |
|---|---|---|
| `go.mod`·`go.sum` | 바뀜 | go-sdk `v1.9.0`. 간접 의존성은 그대로(SDK v1.9.0의 `go.mod`가 같은 판을 요구) |
| `main.go`, `tools/*.go`, `docker/` | 안 바뀜 | 쓰는 API(`NewServer`, `Run`, `StdioTransport`, `AddTool`, `CallToolResult`, `TextContent`)의 시그니처가 같다 |
| `tools/*_test.go` | 안 바뀜 | 기존 테스트가 v1.9.0에서 그대로 통과한다 |
| `verify/8_check.sh` | 한 줄 뺌 | `go.mod`의 `v1.8.0` 줄 확인이 올린 뒤 실패한다(QUESTIONS 1) |
| `verify/31_check.sh` | 새로 | `v1.9.0` 줄 확인과 SDK 경유 테스트 실행 |
| 문서 | 이 기능 문서, #8 메모 한 줄 | README·`CLAUDE.md`에는 고칠 줄이 없다(LLD §4) |

## 데이터 흐름
#8 HLD "데이터 흐름 (v1.8.0)"과 같다. stdio 한 줄 16 MiB 상한, `initialize`(≤ `2025-11-25`)와 `server/discover`(`2026-07-28`) 두 방식, 스키마 검증 실패 → `IsError`, 핸들러 오류 → `SetError` → `IsError`.

## SDK 변화와 우리 판단
근거: `gh release view v1.9.0 --repo modelcontextprotocol/go-sdk`(정식판 2026-11-30, 본문 첫 줄 "equivalent to v1.9.0-pre.1"), 모듈 캐시의 `go-sdk@v1.8.0`·`go-sdk@v1.9.0` 소스 diff, `docs/mcpgodebug.md` "1.9.0" 절. `docs/rough_edges.md`는 두 판이 같다(diff 없음). 아래 줄 번호는 v1.9.0 소스 기준이다.

### 핸들러 오류 감싸기 (#22 경로) — 같음
- `mcp/server.go:442-457`: 핸들러가 `*jsonrpc.Error`가 아닌 `error`를 돌려주면 `errRes.SetError(err)`로 `IsError` 결과를 만든다. v1.8.0 `server.go:419-434`와 같은 코드다. `SetError`(`mcp/protocol.go:409`)도 같다.
- 새로 `server.go:469`: `res.IsError`이면 `StructuredContent`를 싣지 않는다(PR #1397). 우리 도구는 출력 타입이 `any`라 원래 싣지 않으므로 결과가 같다. `TestCallTool_HandlerErrorIsError`가 `StructuredContent == nil`까지 본다.
- 새로 `server.go:1076-1078`: 핸들러가 `nil` 결과를 주면 빈 결과로 바꾼다(PR #1301). 우리 성공 경로는 늘 결과를 만들므로 무관하다.
- `nointernalerrorcode`(PR #1407, `mcp/shared.go:232` `withInternalErrorCode`): 코드 없는 요청 핸들러 오류를 `-32603`으로 보낸다. 도구 핸들러 오류는 위에서 `IsError` 결과가 되고 Go 오류로 나가지 않으므로 이 경로에 오지 않는다. 없는 도구 이름은 원래 `-32602`다(stdio 확인에서 두 판 모두 `-32602`).

### 입력 스키마 검증 — 결과 같음
- `mcp/tool.go`: 인자를 `UseNumber`로 읽고 숫자를 int64/float64로 바꿔 검증한다(PR #1462). 우리 숫자 인자(`tail`, `timeout`, `context_lines`)는 작은 정수라 판정이 같다.
- `mcp/tool.go:103-107`: `arguments: null`을 빈 객체처럼 다룬다(PR #1343). stdio에서 `get_logs` `arguments: null`은 두 판 모두 `IsError`, `missing properties: ["container"]`였다.
- 검증 실패 텍스트 `validating "arguments": …`와 `IsError` 경로(`server.go:425-430`)는 같다.

### 프로토콜 버전·`server/discover` — 같음
- 지원 버전 목록(`mcp/shared.go:59-65`)은 `2026-07-28`·`2025-11-25`·`2025-06-18`·`2025-03-26`·`2024-11-05`로 같다. 새 판 없음(릴리스 노트 첫 문단).
- `initialize` 협상 `negotiatedVersion`(`shared.go:77`)은 마지막 대체값만 바뀌었다(v1.8.0 `2025-11-25` → v1.9.0 `""`). 이 분기는 서버가 `2026-07-28` 이전 판을 하나도 지원하지 않을 때만 닿는다(그런 서버는 `ServerSession.handle`이 먼저 `CodeUnsupportedProtocolVersion`으로 거절한다). 기본 목록을 쓰는 우리는 앞의 분기에서 끝나므로 결과가 같다: 목록에 있는 `2026-07-28` 이전 판은 그대로, 그 밖은 `2025-11-25`.
- `_meta` 버전 분류를 순서 비교에서 목록 포함 여부로 바꿨다(PR #1268, `shared.go:662`). 모르는 버전을 보낸 경우만 달라진다. 운영 클라이언트가 보내는 `2025-11-25`·`2026-07-28`은 같다.
- `server/discover`는 클라이언트가 밝힌 버전이 목록에 있을 때만 세션 상태를 기록한다(`server.go` `discover`). stdio에서 `supportedVersions` 다섯 개, 그 뒤 `tools/list` 17개로 두 판이 같다.
- `2026-07-28` stdio 세션에서 취소된 요청에는 응답을 보내지 않는다(PR #1267). 취소는 클라이언트가 결과를 버린 경우라 영향 없다. docker 명령은 지금처럼 `exec.CommandContext`의 컨텍스트 취소로 멈춘다.

### stdio — 닿지만 해 없음
- `initialize` 전에 다른 요청이 오면 오류 코드가 `0`에서 `-32600`으로 바뀐다(PR #1393, `server.go:2283-2288`, `nopreinitinvalidrequest`). 메시지는 같다. 운영 클라이언트와 TEAMS.md "짧은 실제 확인"은 `initialize`를 먼저 보내므로 해당하지 않는다. 표준 코드라 되돌리지 않는다.
- 한 줄 16 MiB 상한이 읽기 경계와 무관하게 지켜진다(PR #1510). 상한 값과 `StdioTransport` 필드는 같다(`mcp/transport.go:122-137`).
- stdio 배치 안의 알림을 무시한다(PR #1277). 운영 클라이언트는 배치를 보내지 않는다.

### MCPGODEBUG
쓰지 않는다. 새 항목 8개(모두 v1.11.0에서 없어짐):

| 옵션 | 우리에게 |
|---|---|
| `structuredcontentfloat64` | 클라이언트 쪽 `StructuredContent` 숫자 읽기. 해당 없음 |
| `disablepromptargsvalidation` | 프롬프트 없음. 해당 없음 |
| `allowmissingclientparams` | 클라이언트 쪽. 해당 없음 |
| `nopreinitinvalidrequest` | 위 "stdio". 닿지만 되돌릴 까닭 없음 |
| `nointernalerrorcode` | 위 "핸들러 오류". 도구 오류 경로에 오지 않음 |
| `fatalnewprotocolerrors` | HTTP 클라이언트. 해당 없음 |
| `followallredirects` | HTTP 클라이언트. 해당 없음 |
| `demotesessionlifecyclelog` | 켤 때만 동작(로그 수준). 쓰지 않음 |

없어진 7개(`customresnotfounderrcode`, `hintomitempty`, `allowsessionsinstateless`, `nomethodnotfoundcodeinerror`, `noprotocolerrorbody`, `nowrapinvalidparams`, `disablecompleteparamsvalidation`)는 #8에서도 쓰지 않았다. v1.8.0의 `plaintextstatefulrejection`·`blockingcancelnotify`는 v1.10.0까지 남는다(여전히 해당 없음).

### 해당 없음 (한 줄씩)
- HTTP 전송(리다이렉트 제한, `StreamKeepAlive`, SEP-2243 헤더, SSE 파싱, `OnRequestSummary`): stdio만 쓴다.
- 클라이언트 쪽(캐시 512개 상한, `ClientSession.Discover`, MRTR 재시도, `CommandTransport.MaxLineLength`): 우리는 서버다.
- OAuth·`oauthex`: 인증을 쓰지 않는다.
- 구독·`subscriptions/listen`·`ServerSession.Notify*`·리소스·프롬프트·completion: 도구만 등록한다.

## 테스트
- 기존 테스트가 위 경로를 이미 고정한다: 핸들러 오류(`TestCallTool_HandlerErrorIsError`, 17개 도구), 키 없음·타입 틀림(`TestCallTool_MissingRequiredKeyIsError`), 버전(`TestProtocolVersions_ListTools`), 스키마(`TestToolsList_Required`).
- 새 테스트는 더하지 않는다. 우리 경로에서 바뀐 것은 `initialize` 전 요청의 오류 코드 하나인데, 운영 클라이언트가 밟지 않는 경로이고 SDK 자체 동작이다. 검사는 기능보다 작게 한다.

## scratch 확인 (2026-12-07, 워크트리 밖 임시 복사본, 끝난 뒤 지움)
- `go get github.com/modelcontextprotocol/go-sdk@v1.9.0 && go mod tidy`: `go.mod`는 require 한 줄만, `go.sum`은 go-sdk 두 줄만 바뀌었다.
- 전체 확인 명령 통과. `TestCallTool_HandlerErrorIsError`, `TestCallTool_MissingRequiredKeyIsError`, `TestProtocolVersions_ListTools`, `TestToolsList_Required` 모두 PASS.
- `verify/1`·`2`·`3`·`15`·`22_check.sh`는 0, `verify/8_check.sh`만 `go.mod` `v1.8.0` grep에서 1.
- v1.8.0·v1.9.0 바이너리로 같은 stdio 입력(Docker를 부르지 않는 호출만)을 보냈다. `initialize` `2025-06-18`·`2025-11-25`의 버전 응답, `tools/list` 17개, `get_logs {"container":""}` → `IsError`(`container name or ID is required`), `get_logs {}`·`arguments: null` → `IsError`(`missing properties: ["container"]`), 없는 도구 → `-32602`, `server/discover`(`2026-07-28`) `supportedVersions` 다섯 개와 `tools/list` 17개가 두 판 모두 같았다. 다른 것은 `initialize` 전 `tools/list`의 오류 코드(`0` → `-32600`) 하나였다.

## 고른 방식
- **의존성만 올리고 제품 코드·테스트는 그대로 둔다.** API가 호환되고 우리 경로의 동작이 같다.
- **stdio 확인은 Docker를 부르지 않는 호출로 한다.** 빈 `container`(핸들러 오류)와 키 없음(검증 오류)은 docker 전에 끝난다. #8의 `list_containers`·`orbstack_status` 호출은 SDK 변화를 보는 데 필요 없다.
- **`verify/8_check.sh`의 버전 줄만 뺀다.** 그 테스트들은 여전히 뜻이 있고, 버전 확인은 지금 판을 정하는 `31_check.sh`가 맡는다.

## 버린 방식
- **v1.9.0 변화를 고정하는 새 테스트(예: `initialize` 전 `-32600`).** SDK 동작을 다시 시험하는 것이고 우리 도구 기능이 아니다.
- **`verify/8_check.sh`의 `v1.8.0`을 `v1.9.0`으로 바꾸기.** #8 스크립트가 #31의 판을 확인하게 되어 SDK를 올릴 때마다 옛 스크립트를 고쳐야 한다.
- **`nopreinitinvalidrequest=1`로 예전 코드 유지.** 표준 코드가 맞고 v1.11.0에서 없어진다.
