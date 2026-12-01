# SRS — #8 MCP Go SDK 올리기 (v1.3.1 → v1.8.0)

## 목적
`github.com/modelcontextprotocol/go-sdk`를 v1.3.1에서 v1.8.0으로 올린다. 도구를 더하거나 빼지 않는다. 의존성과 SDK가 정하는 동작(프로토콜, 입력 검증 오류)만 바뀐다.

AI 클라이언트가 하게 되는 일은 바뀌지 않는다. 도구 17개(조회·디버깅·조작)는 이름, 인자, 출력이 그대로다. 바뀌는 것은 두 가지다.
- 필수 인자 키가 빠졌거나 인자 타입이 틀린 호출의 응답이 JSON-RPC 오류에서 도구 결과(`IsError: true`)로 바뀐다.
- 서버가 새 프로토콜 `2026-07-28`(상태 없음, `server/discover`)도 받는다. 예전 `initialize` 방식도 그대로 받는다.

## 현재 상태 (2026-12-01, 코드와 SDK 소스로 확인)
- `go.mod`: `go-sdk v1.3.1`. 지원 protocolVersion은 `2025-11-25`·`2025-06-18`·`2025-03-26`·`2024-11-05`다.
- `main.go`: `mcp.NewServer(&mcp.Implementation{…}, nil)` → `tools.RegisterAll` → `server.Run(ctx, &mcp.StdioTransport{})`.
- `tools/`: 도구 17개가 모두 `mcp.AddTool(server, &mcp.Tool{…}, func(ctx, req, args) (*mcp.CallToolResult, any, error))`로 등록한다. 핸들러 오류는 각 도구의 래퍼가 `CallToolResult{IsError: true}`로 직접 싼다. `Tool.Annotations`는 쓰지 않는다.
- 필수 키가 없는 호출은 v1.3.1이 핸들러 전에 `-32602 invalid params`로 거절한다. #1 QUESTIONS 1 (가)가 이 동작을 그대로 두기로 했다. 지금 이 동작을 단언하는 테스트는 없다.
- 운영 클라이언트: Claude Code 2.1.x와 Claude 데스크톱 6.x의 번들에는 `2025-11-25`와 `2026-07-28` 두 버전 상수가 모두 있다. 실제로 어느 버전을 보내는지는 연결해 봐야 안다.

## 기능 요구
- FR-1 `go.mod`의 `github.com/modelcontextprotocol/go-sdk`를 `v1.8.0`으로 올리고 `go mod tidy`로 간접 의존성을 맞춘다. `go` 지시어(1.25.0)는 그대로 둔다.
- FR-2 제품 코드(`main.go`, `tools/*.go` 도구 17개, `docker/`)는 API가 호환되므로 고치지 않는다. 빌드와 기존 테스트가 그대로 통과해야 한다. 테스트 쪽은 FR-8 때문에 `tools/schema_test.go`의 헬퍼에 클라이언트 protocolVersion을 고르는 함수 하나만 더한다.
- FR-3 서버는 protocolVersion `2024-11-05`·`2025-03-26`·`2025-06-18`·`2025-11-25`의 `initialize`를 받아 그 버전으로 답한다. `2026-07-28`은 `server/discover`와 요청마다 붙는 `_meta`로 받는다. `initialize`에 `2026-07-28`을 보내면 `2025-11-25`로 내려 답한다(SDK 동작).
- FR-4 어느 버전으로 붙든 `tools/list`는 도구 17개를 돌려준다.
- FR-5 필수 키가 없거나 인자 타입이 틀린 호출은 `IsError: true` 결과가 된다. 텍스트는 SDK 메시지다(예: `validating "arguments": validating root: required: missing properties: ["container"]`). 핸들러와 docker는 불리지 않는다.
- FR-6 필수 인자가 빈 값(`""`)인 호출, 그리고 핸들러 오류는 지금처럼 `IsError: true` 결과다. 텍스트도 같다.
- FR-7 바뀐 오류 동작을 문서에 적는다: 이 기능 문서, #1 기능 문서(SRS·HLD·LLD·VERIFY의 해당 줄 옆), `CLAUDE.md` "Key Design Decisions".
- FR-8 새 동작을 테스트로 고정한다: (a) 필수 키 없음 → `IsError`, docker 호출 0회. (b) 클라이언트 protocolVersion `2025-06-18`·`2025-11-25`·`2026-07-28` 각각에서 `tools/list` 17개.

## 비기능 요구
- `MCPGODEBUG`는 쓰지 않는다. 우리가 영향을 받는 변경 가운데 되돌릴 것이 없다(HLD "MCPGODEBUG").
- `ServerOptions.SupportedProtocolVersions`로 버전을 좁히지 않는다. 기본값(SDK가 아는 다섯 버전 모두)을 쓴다.
- 출력에 새로 실리는 비밀은 없다. 새 `IsError` 텍스트에는 빠진 키 이름과 스키마 경로만 들어간다. 환경 변수 값 가리기(#3)는 핸들러 안의 동작이라 그대로다.

## 범위 밖
- 도구마다 있는 오류 래퍼(`CallToolResult{IsError:true}`를 직접 만드는 부분) 걷어내기. 걷어내도 결과는 같지만 도구 17개를 모두 건드리는 리팩터링이다. 하려면 따로 이슈로 한다(QUESTIONS 2).
- `ToolAnnotations`(`ReadOnlyHint`·`DestructiveHint`) 넣기. HANDOFF의 별도 후보다.
- 기본으로 광고되는 `logging` capability 끄기. `2026-07-28`에서 폐기 예정이지만 지금 클라이언트에 해가 없고, 끄는 것은 동작 변경이다.
- HTTP 전송, `subscriptions/listen`, MRTR, 캐시 힌트(`ttlMs`·`cacheScope`) 설정. stdio 도구 서버인 우리는 쓰지 않는다.
- v1.9.0 이상으로 올리기(QUESTIONS 1).
- 운영 바이너리 교체와 사용자 재연결. 릴리스 때 배포팀·PM이 한다.

## 받아들이는 조건
- 전체 확인 명령 `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`이 통과한다.
- `go.mod`의 go-sdk가 `v1.8.0`이다.
- 새 테스트(FR-8)가 통과한다. `verify/8_check.sh`가 0으로 끝난다.
- stdio 짧은 실제 확인(LLD "검증 계획")에서 다음을 본다.
  - `initialize`를 `2025-06-18`과 `2025-11-25`로 보내면 같은 버전으로 답한다. 두 경우 모두 `tools/list`가 17개다.
  - `server/discover`(`_meta` protocolVersion `2026-07-28`)의 `supportedVersions`에 `2026-07-28`과 `2025-11-25`가 있고, 같은 방식의 `tools/list`가 17개다.
  - `list_containers`·`orbstack_status` 호출이 `isError` 없이 텍스트를 돌려준다. `get_logs {}`는 `isError: true`와 `missing properties: ["container"]`를 돌려준다.
- 바뀐 오류 동작이 FR-7의 문서에 적혀 있다.
- 운영 클라이언트(Claude Code, Claude 데스크톱)에서 서버를 다시 연결해 17개가 보이고 호출되는지는 **릴리스 뒤에 PM이 사용자와 확인한다**. 이 기능 브랜치의 받아들이는 조건에는 넣지 않는다.
