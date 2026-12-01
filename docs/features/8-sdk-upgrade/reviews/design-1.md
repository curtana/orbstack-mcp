# 설계 검수 1회차 — #8 MCP Go SDK 올리기 (v1.3.1 → v1.8.0)

- 판정: **통과**
- 검증한 커밋: `9c46a644bf05298b1389afbdbba44aecb622d033` (`feature/8-sdk-upgrade`)
- 날짜: 2026-12-01
- 방법: 검증 워크트리 `.claude/worktrees/verify-8-design-1`(분리 HEAD)에서 문서를 읽었다. 같은 커밋을 `git archive`로 임시 폴더에 풀어 v1.8.0으로 올려 보고, 끝난 뒤 둘 다 지웠다. 상태를 바꾸는 docker·orbctl 명령은 쓰지 않았다(stdio 확인에서 읽기 도구 `list_containers`·`orbstack_status`만 불렀다).

## 확인한 것

### 1. API 시그니처 (모듈 캐시 `go-sdk@v1.3.1`, `go-sdk@v1.8.0`의 `mcp/` 대조)
- 다음 시그니처는 두 버전이 같다.
  - `AddTool[In, Out]`, `ToolHandlerFor`, `NewServer`, `(*Server).Run`, `(*Server).Connect`
  - `NewClient`, `(*Client).Connect`, `NewInMemoryTransports`
  - `(*ClientSession).InitializeResult`, `ListTools`, `CallTool`
  - `CallToolResult`
- `StdioTransport`에는 `MaxLineLength int`가 새로 생겼다. `DefaultMaxLineLength = 16 * 1024 * 1024`다. LLD §2와 같다.
- `ClientSessionOptions.ProtocolVersion`은 v1.8.0에서 공개 필드다. v1.3.1에서는 비공개 `protocolVersion`이다. 그래서 LLD §3.3의 "v1.3.1에서 컴파일 안 됨"이 맞다.
- 임시 복사본에서 `go get …@v1.8.0 && go mod tidy`를 돌렸다. 결과 `go.mod`가 LLD §1의 목록과 한 줄도 다르지 않다. `go 1.25.0`도 그대로다.
- 제품 코드를 고치지 않고 전체 확인이 통과했다.

### 2. 바뀐 동작이 문서에 있는가
| 변화 | 소스·실측 | 문서 |
|---|---|---|
| -32602 → `IsError` | v1.8.0 `server.go` `toolForErr`가 `SetError(fmt.Errorf("validating \"arguments\": %v", err))`를 쓴다. v1.3.1은 `ErrInvalidParams`로 감쌌다. 실측 결과는 다음과 같다. v1.3.1 바이너리는 `{"code":-32602,"message":"invalid params: validating …"}`, v1.8.0은 `isError:true`와 `validating "arguments": … missing properties: ["container"]`. 타입이 틀린 경우(`show_env_values:"true"`)도 `IsError`이고, 텍스트는 `validating "arguments": … type: true has type "string", want "boolean"`다 | SRS FR-5, HLD, LLD §4, #1 SRS·HLD·LLD·QUESTIONS 메모, CLAUDE.md·#1 VERIFY.md(개발팀 Task 2) |
| `ttlMs`·`cacheScope` | `protocol.go`에 `TTLMs`·`CacheScope`가 있다. 실측으로 `tools/list`와 `server/discover`에 `ttlMs: 0`, `cacheScope: "public"`이 나온다 | HLD "그 밖에 출력에 보이는 변화" |
| JSON 이스케이프 | v1.8.0 `internal/jsonrpc2/messages.go`에 `SetEscapeHTML(false)`가 있고 v1.3.1에는 없다. `mcpgodebug.md`에 1.4.0 `jsonescaping` 추가, 1.6.0 제거가 적혀 있다 | HLD 같은 절 |
| 프로토콜 협상 | `shared.go` `negotiatedVersion`과 지원 목록 5개가 HLD와 같다 | SRS FR-3, HLD |
| MCPGODEBUG | v1.8.0 소스의 `mcpgodebug.Value(...)` 9개가 HLD 표의 9개와 같다 | HLD 표 |

v1.3.1과 v1.8.0 바이너리의 `tools/list` 도구 정의 17개를 비교했다. 내용이 똑같다. capabilities(`logging`, `tools.listChanged`)도 같다.

### 3. 운영 클라이언트 호환 근거
- 이 Mac의 Claude Code 2.1.332 바이너리를 읽기만 했다. `2026-07-28`과 `2025-11-25` 문자열이 모두 들어 있다.
- Claude 데스크톱 6.28899.6의 `app.asar`도 읽기만 했다. 두 문자열이 모두 들어 있다. SRS·HLD의 주장과 맞는다.
- 서버 쪽 확인: v1.8.0 임시 바이너리의 stdio 응답을 버전별로 봤다.
  - `initialize`: `2024-11-05`·`2025-03-26`·`2025-06-18`·`2025-11-25`는 보낸 버전 그대로 답한다. `2026-07-28`은 `2025-11-25`로 답한다.
  - `server/discover`(`_meta` `2026-07-28`)의 `supportedVersions`에 5개가 모두 있다.
  - 모든 경우 `tools 17`이고, `list_containers`·`orbstack_status`는 `isError False`다.
  - 그래서 클라이언트가 어느 버전을 보내도 붙는다는 판단에 근거가 있다. 실제 재연결 확인을 릴리스 뒤 PM 몫으로 둔 것도 맞다.

### 4. 검증 계획과 `verify/8_check.sh`
- LLD §3의 헬퍼와 테스트 2개를 임시 복사본에 그대로 써 보았다. v1.8.0에서 통과한다.
  - `InitializeResult().ProtocolVersion`은 `2026-07-28`(discover 경로)에서도 nil이 아니다. 값도 요청한 버전과 같다.
  - `mock.Calls()`는 0이다.
- v1.3.1 바이너리는 `get_logs {}`에 -32602를 돌려준다. 그래서 `TestCallTool_MissingRequiredKeyIsError`가 지금 코드에서 실패한다는 red 주장이 맞다.
- `verify/8_check.sh`의 `grep`은 tidy 뒤 `go.mod`의 한 줄 `require`와 맞는다. `-run`이 가리키는 기존 테스트 4개는 이름 그대로 있다.
- LLD §6.3의 stdio 스크립트 (a)·(b)를 그대로 돌렸다. 기대 결과가 나온다.

### 5. WORK_ORDER만으로 구현할 수 있는가
- 가능하다. Task 1~3의 파일, 정확한 이름, 명령, 완료 조건이 LLD와 어긋나지 않는다.
- "Do not touch" 목록과 범위 밖(래퍼 걷어내기, Annotations, logging 끄기, v1.9.0)이 SRS·HLD·QUESTIONS와 같다.
- 요청 밖의 기능·검사·옵션은 들어 있지 않다.

### 6. 문서 갱신 범위
- `CLAUDE.md` "Key Design Decisions" 한 줄과 #1 `VERIFY.md` 13번째 줄(`-32602`)은 개발팀이 한다. #1 SRS·HLD·LLD·QUESTIONS 메모는 설계팀이 이미 넣었다. `reviews/`는 고치지 않는다.
- README에는 SDK 버전이나 -32602가 없다. 그래서 고칠 것이 없다는 판단이 맞다.
- 설계 diff에서 비밀이나 개인 표지를 찾지 못했다.

## 메모 (반려 사유 아님)
- `go test -run`이 아무 테스트와도 맞지 않으면 `ok`로 끝난다. 개발팀은 `verify/8_check.sh`의 `-v` 출력에 새 테스트 2개(하위 3개 포함)가 `--- PASS`로 찍히는지 VERIFY.md에 적어 두면 좋다.
- FR-5의 "인자 타입 틀림 → `IsError`"는 LLD §4에만 있고 테스트 표에는 없다. 실측으로는 맞다. `container_inspect {"container":"x","show_env_values":"true"}`를 표에 한 줄 더하면 고정된다. 선택이다.
- `ttlMs`·`cacheScope`는 `2024-11-05` 같은 예전 `initialize` 연결의 `tools/list`에도 붙는다. HLD 문구로도 틀리지는 않는다.
- LLD §5의 CLAUDE.md 문장은 바깥 백틱 안에 백틱이 또 있다. 개발팀은 바깥 백틱을 빼고 안쪽 문장만 옮기면 된다(WORK_ORDER의 grep 조건에는 영향이 없다).
- #1 HLD의 "데이터 흐름" 그림(10번째 줄 `─실패→ JSON-RPC -32602`)과 "SDK 확인 (go-sdk v1.3.1)" 절에는 #8 메모가 없다. 절 제목에 v1.3.1이 적혀 있고 같은 문서 "선택한 방식" 3에 메모가 있으므로 그대로 두어도 된다.
- `docs/HANDOFF.md` 24번째 줄의 #8 항목은 릴리스 때 배포팀이 갱신한다.
- 없는 도구 이름의 응답은 v1.8.0에서 `{"code":-32602,"message":"unknown tool …"}`다. LLD §4의 "JSON-RPC 오류, 같음"과 맞는다.
