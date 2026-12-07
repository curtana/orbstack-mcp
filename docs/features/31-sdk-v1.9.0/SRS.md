# SRS — #31 MCP Go SDK 올리기 (v1.8.0 → v1.9.0)

## 목적
`github.com/modelcontextprotocol/go-sdk`를 v1.8.0에서 최신 안정판 v1.9.0(2026-11-30)으로 올린다. #8 QUESTIONS 1에서 다음 SDK 이슈로 넘긴 일이다. 도구를 더하거나 빼지 않는다.

AI 클라이언트가 하게 되는 일(도구 17개로 조회·디버깅·조작)은 바뀌지 않는다. 도구 이름, 인자, 출력, 오류 텍스트가 그대로다. v1.9.0은 새 프로토콜 버전이 없고 보안·스펙 맞춤이 중심이다(HLD "SDK 변화와 우리 판단").

## 현재 상태 (2026-12-07, develop `63a2aa7`)
- `go.mod`: `go-sdk v1.8.0`, `go 1.25.0`.
- `main.go`: `mcp.NewServer(&mcp.Implementation{…}, nil)` → `tools.RegisterAll` → `server.Run(ctx, &mcp.StdioTransport{})`. `ServerOptions`·`MCPGODEBUG`는 쓰지 않는다.
- `tools/`: 도구 17개 모두 핸들러 오류를 `return nil, nil, err`로 돌려주고 SDK가 `SetError`로 `IsError` 결과를 만든다(#22).
- 이 동작은 `tools/schema_test.go`의 `TestCallTool_HandlerErrorIsError`(핸들러 오류), `TestCallTool_MissingRequiredKeyIsError`(키 없음·타입 틀림), `TestProtocolVersions_ListTools`(`2025-06-18`·`2025-11-25`·`2026-07-28`)가 고정한다.

## 기능 요구
- FR-1 `go.mod`의 go-sdk를 `v1.9.0`으로 올리고 `go mod tidy`로 맞춘다. 간접 의존성과 `go 1.25.0`은 바뀌지 않는다(scratch 확인, LLD §1).
- FR-2 제품 코드(`main.go`, `tools/*.go`, `docker/`)와 기존 테스트는 고치지 않는다. 그대로 컴파일되고 통과한다.
- FR-3 다음은 v1.8.0과 같다. 이미 있는 테스트와 stdio 확인으로 보는 범위는 `2025-06-18`·`2025-11-25`·`2026-07-28`이다.
  - 핸들러 오류 → `IsError: true`, 텍스트는 `err.Error()` 하나.
  - 필수 키 없음·인자 타입 틀림 → `IsError: true`, 텍스트 `validating "arguments": …`. docker를 부르지 않는다.
  - `initialize` `2025-06-18`·`2025-11-25`는 그 버전으로 답한다(`2024-11-05`·`2025-03-26`도 지원 목록에 그대로 있지만 테스트·stdio 확인 대상은 아니다. 설계 검수 때 확인함). `2026-07-28`은 `server/discover`로 받는다. 어느 쪽이든 `tools/list`는 17개다.
- FR-4 v1.9.0에서 바뀐 동작 가운데 우리에게 닿는 것을 이 기능 문서(HLD)에 적는다.
- FR-5 `verify/8_check.sh`는 `go.mod`에서 `v1.8.0` 줄을 찾으므로 올린 뒤 실패한다. 그 줄을 빼고(테스트 확인은 그대로) 새 `verify/31_check.sh`가 `v1.9.0`을 확인한다(QUESTIONS 1).

## 비기능 요구
- `MCPGODEBUG`는 쓰지 않는다. v1.9.0의 새 항목 8개 가운데 되돌릴 것이 없고, 없어진 7개는 우리가 쓰지 않았다(HLD "MCPGODEBUG").
- 출력에 새로 실리는 것은 없다. 환경 변수 값 가리기(#3)는 핸들러 안 동작이라 그대로다. 비밀 관련 사용자 결정이 필요한 변화는 없다.
- 새 테스트는 더하지 않는다. 바뀐 동작 가운데 우리 경로에서 보이는 것이 없어서 고정할 것이 없다(HLD "테스트").

## 범위 밖
- `MCPGODEBUG`·`ServerOptions`(`SupportedProtocolVersions` 등)·`StdioTransport.MaxLineLength` 설정.
- 새 v1.9.0 API(`ServerSession.Notify*`, `ClientSession.Discover`, `Annotations.SetPriority`, `StreamKeepAlive` 등) 쓰기.
- `ToolAnnotations` 넣기(별도 후보).
- `README.md`·`CLAUDE.md` 고치기. SDK 버전을 적은 곳이 없고, 적힌 동작(`since go-sdk v1.5.0`…)은 v1.9.0에서도 맞다.
- `docs/HANDOFF.md`·`docs/handoff/`·`docs/releases/`(배포팀 문서).
- 운영 바이너리 교체와 클라이언트 재연결 확인. 릴리스(v0.5.0) 뒤에 PM이 사용자와 한다.

## 받아들이는 조건 (이슈 본문 + QUESTIONS 1)
- 전체 확인 명령 `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`이 통과한다.
- `go.mod`의 go-sdk가 `v1.9.0`이다.
- v1.8.0 → v1.9.0에서 바뀐 동작 가운데 우리에게 닿는 것(오류 감싸기, 입력 검증, 프로토콜 버전, stdio)이 HLD에 적혀 있다.
- stdio 짧은 실제 확인(LLD §5.4)에서 도구 17개, 핸들러 오류 `IsError`, 키 없음 `IsError`를 본다.
- `verify/31_check.sh`와 고친 `verify/8_check.sh`가 0으로 끝난다(이 줄은 이슈 본문이 아니라 QUESTIONS 1의 결정에서 나왔다).
- 운영 클라이언트 재연결 확인은 릴리스 뒤에 PM이 사용자와 한다. 이 브랜치의 조건에는 넣지 않는다.
