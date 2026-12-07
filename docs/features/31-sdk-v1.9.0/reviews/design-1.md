# 설계 검수 1회차 — #31 MCP Go SDK 올리기 (v1.8.0 → v1.9.0)

- 판정: **통과**
- 검증한 커밋: `eefd9cde2766736130f4a9f855330b49d81b2eca` (`feature/31-sdk-v1.9.0`, PR #32 head와 같음)
- 날짜: 2026-12-07
- 방법: 검증 워크트리 `.claude/worktrees/verify-31-design-1`(분리 HEAD)에서 문서를 읽고, 같은 곳에서 `go.mod`를 v1.9.0으로 바꿔(커밋하지 않음) 확인한 뒤 되돌리고 워크트리를 지웠다. v1.8.0·v1.9.0 바이너리는 워크트리 밖 임시 폴더에 빌드했고 끝난 뒤 지웠다. Docker는 부르지 않았다(모든 `tools/call`은 docker 전에 끝나는 입력).

## 확인한 것

### 1. 1차 자료
- `gh release view v1.9.0 --repo modelcontextprotocol/go-sdk`: 정식판 `2026-11-30T13:31:37Z`, 프리릴리스 아님, 본문 첫 줄 "This release is equivalent to v1.9.0-pre.1". `v1.9.0-pre.1`은 `2026-11-17T10:02:09Z`. GitHub compare `v1.9.0-pre.1...v1.9.0`도 `identical`(파일 0개). #8 QUESTIONS 메모의 날짜 정정이 맞다.
- 모듈 캐시 `go-sdk@v1.9.0` 소스와 HLD·LLD 인용 줄:

| 인용 | 실제 | 판단 |
|---|---|---|
| `server.go:442-457` 핸들러 오류 → `SetError` | 442 `// Call typed handler.` ~ 457 `}` | 맞음. v1.8.0 `server.go:419-434`와 코드 같음 |
| `server.go:425-430` 검증 실패 | `applySchema` → `SetError(validating "arguments")` | 맞음 |
| `server.go:469` | `if asksForInput(res) \|\| res.IsError {` | 맞음 |
| `server.go:1076-1078` | `if res == nil { res = new(CallToolResult) }` | 맞음 |
| `server.go:2283-2288` | 초기화 전 요청 → `nopreinitinvalidrequest` 아니면 `CodeInvalidRequest` | 맞음 |
| `shared.go:59-65` | `supportedProtocolVersions` 다섯 개 | 맞음. v1.8.0과 같음 |
| `shared.go:232` | `func withInternalErrorCode` | 맞음 |
| `shared.go:662` | `slices.Contains(supportedProtocolVersions, …)` | 맞음 |
| `tool.go:103-107` | `arguments: null` → 빈 map | 맞음 |
| `protocol.go:409` `SetError` | 두 판 본문 같음 | 맞음 |
| `transport.go:122-137` | `DefaultMaxLineLength = 16 MiB`, `StdioTransport.MaxLineLength` | 맞음. v1.8.0과 같음 |

- `docs/rough_edges.md` 두 판 diff 없음. `docs/mcpgodebug.md` "1.9.0" 절의 새 항목 8개(1.11.0에서 없어짐)와 없어진 7개가 HLD 표와 같다. `plaintextstatefulrejection`·`blockingcancelnotify`는 "1.8.0" 절에 "removed in 1.10.0"으로 남아 있어 HLD와 맞다.
- HLD가 든 PR 번호(#1510, #1393, #1407, #1397, #1301, #1343, #1462, #1267, #1268, #1277)가 모두 릴리스 노트에 있다.

### 2. "제품 코드 변경 없음, 동작 같음" 독립 확인
- `go get github.com/modelcontextprotocol/go-sdk@v1.9.0 && go mod tidy`: `go.mod`는 require 한 줄, `go.sum`은 go-sdk 두 줄만 바뀌었다. indirect 8개와 `go 1.25.0`은 그대로. LLD §1과 같다.
- 제품 코드·테스트를 고치지 않고 전체 확인 `test -z "$(gofmt -l .)" && go vet ./... && go test ./...` 통과.
- `verify/1`·`2`·`3`·`15`·`22_check.sh` 0, `verify/8_check.sh`만 1(5행 `v1.8.0` grep). LLD §5.2대로 그 줄을 뺀 사본은 0. LLD §5.3의 `31_check.sh` 본문을 임시 폴더에 그대로 써서 돌리면 v1.9.0에서 0(PASS 4줄), v1.8.0으로 되돌리면 1. 2행 주석과 5행 grep의 줄 번호가 실제 파일과 맞다.
- stdio(v1.8.0·v1.9.0 바이너리에 같은 입력):

| 입력 | v1.8.0 | v1.9.0 |
|---|---|---|
| `initialize` `2025-06-18`·`2025-11-25` → `tools/list` | 그 버전, 17 | 같음 |
| `initialize` `2024-11-05`·`2025-03-26`(v1.9.0만) | — | 그 버전, 17 |
| `initialize` `2026-07-28`(v1.9.0만) | — | `2025-11-25`로 답, 17 |
| `get_logs {"container":""}` | `isError` `container name or ID is required`, `structuredContent` 없음 | 같음 |
| `get_logs {}`·`arguments: null` | `isError` `validating "arguments": … missing properties: ["container"]` | 같음 |
| `get_logs` `tail:"x"`(타입 틀림) | `isError` `validating "arguments": … type: x has type "string"…` | 같음 |
| 없는 도구 | `-32602` `unknown tool "nope"` | 같음 |
| `server/discover`(`2026-07-28`) → `tools/list` | `supportedVersions` 다섯 개, 17 | 같음 |
| `initialize` 전 `tools/list` | 코드 `0` | 코드 `-32600`, 메시지 같음 |

  HLD "scratch 확인"의 결론(다른 것은 초기화 전 오류 코드 하나)과 같다.

### 3. 문서끼리
- 이슈 본문 받아들이는 조건 5개 → SRS 받아들이는 조건 → LLD §5 → WORK_ORDER Task 1~3이 빠짐없이 이어진다. SRS의 `verify/*_check.sh` 조건은 QUESTIONS 1 답(가)에서 온 것이고 WORK_ORDER Task 2와 맞다.
- QUESTIONS 1·2의 답(가)가 HLD "고른 방식·버린 방식", LLD §5.2·5.3, WORK_ORDER("Do not add tests")와 맞다.
- WORK_ORDER의 금지 목록이 SRS "범위 밖"과 맞고, LLD 절 번호(§1, §4, §5.2, §5.3, §5.4)를 바르게 가리킨다. 스크립트 본문과 기대 출력이 LLD에 다 있어 WORK_ORDER만 보고 일할 수 있다.
- `docs/features/8-sdk-upgrade/VERIFY.md` 8행이 LLD §4가 말한 `v1.8.0` 줄 확인 문장이다. 지금 그 파일에 `#31`이 없으므로 Task 3 완료 조건(`grep -n '#31'` 한 줄)이 성립한다.
- README 5행·`CLAUDE.md` 7행은 SDK 링크만 있고 판 번호가 없다. `CLAUDE.md`의 "since go-sdk v1.5.0" 문장은 위 stdio 결과대로 v1.9.0에서도 맞다.

### 4. 범위
- 바뀌는 것은 `go.mod`·`go.sum`, 검증 스크립트 둘, 기능 문서, #8 문서 메모 두 줄뿐이다. 새 테스트·옵션·API 사용·도구 변화가 없다. 요청을 넘지 않는다.

### 5. 비밀·개인정보
- `git diff origin/develop...eefd9cd`에 홈 폴더 절대 경로, 계정명, 이메일이 없다. `.git/info/personal-patterns` 대조 0건. 경로는 `~/.local/bin/orbstack-mcp`(운영 위치 표기)와 `<임시 폴더>`뿐이다.

## 메모 (반려 사유 아님)
- HLD "프로토콜 버전": "`negotiatedVersion`(`shared.go:77`)은 바뀌지 않았다"는 정확하지 않다. 마지막 대체값이 `2025-11-25` 고정에서 `""`로 바뀌었다. 서버가 `2026-07-28`보다 옛 판을 하나도 지원하지 않을 때만 닿는 분기라 기본 목록을 쓰는 우리에게는 결과가 같다.
- SRS 받아들이는 조건의 "stdio 짧은 실제 확인(LLD §5.3)"은 §5.4가 맞다(§5.3은 `31_check.sh`). WORK_ORDER는 §5.4로 바르게 적었다.
- SRS FR-3은 `2024-11-05`·`2025-03-26`도 "이미 있는 테스트와 stdio 확인으로 본다"고 하지만, 테스트(3개 판)와 LLD §5.4(2개 판) 어느 쪽도 이 둘을 부르지 않는다. 이번 검수에서 직접 확인해 둘 다 그 판·도구 17개로 답했다.
- SRS 받아들이는 조건 제목이 "(이슈 본문)"인데 `verify/*_check.sh` 줄은 이슈 본문에 없는 추가(QUESTIONS 1 결과)다.
