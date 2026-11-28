# 설계 검수 1회차 — #1 도구 스키마의 필수 필드가 설명과 다르다

- 판정: **통과**
- 검수한 커밋: `1aeb0d2` (feature/1-schema-required)
- 날짜: 2026-11-28
- 대상: SRS.md, HLD.md, LLD.md, WORK_ORDER.md, QUESTIONS.md

## 직접 확인한 것

설계의 주장을 믿지 않고 코드와 go-sdk v1.3.1(`$(go env GOMODCACHE)/github.com/modelcontextprotocol/go-sdk@v1.3.1/mcp/`)로 다시 봤다. 실험은 `git archive 1aeb0d2`를 워크트리 밖 임시 폴더에 풀어서 했고, 끝난 뒤 지웠다. 기능 워크트리는 이 보고서 말고는 바꾸지 않았다.

- SDK 검증 위치: `server.go:284` `toolForErr` → `server.go:319-325`에서 `applySchema`(`tool.go:69-104`, 검증은 `tool.go:94` `resolved.Validate`)가 실패하면 `jsonrpc2.ErrInvalidParams`로 돌려주고 핸들러를 부르지 않는다. `tool.go:41-42` 문서도 같다. HLD와 맞다.
- in-memory 서버(`RegisterAll` + `NewInMemoryTransports`)의 `tools/list`: 도구 13개, `required`가 SRS 표와 13개 모두 같다.
- 지금 코드에서 `container_stats {}`, `container_inspect {"container":"mycontainer"}` → `invalid params: validating "arguments": validating root: required: missing properties: [...]`. 이슈의 증상과 같다.
- `restart_service {"container":""}` → SDK를 통과해 mock에 `restart --time 10 ""`가 불렸다. `get_logs {"container":""}` → `IsError: true`, "container name or ID is required". `""`가 스키마 검증을 통과한다는 주장이 맞다.
- `compose_up {}` → 프로토콜 오류(`missing properties: ["project"]`), docker는 불리지 않는다. QUESTIONS 1의 설명과 맞다.
- LLD §1대로 두 필드에 `omitempty`를 붙이자, `container_stats` `required` 없음, `container_inspect` `required` `["container"]`. 다른 11개는 그대로였다. 두 `CallTool`은 `IsError: false`였고, mock 키(`stats --no-stream --format {{json .}}`, `inspect mycontainer` + 기존 `inspectJSON`)도 LLD §4·WORK_ORDER Task 1과 맞았다. `go test ./...`도 통과했다.
- 핸들러: LLD §2의 다섯 파일 여섯 함수는 지금 첫머리에 빈 값 검사가 없다. 검사를 맨 앞에 넣으면 어떤 `exec`보다 먼저다(`compose_up/down`은 `discoverWorkDir`보다 먼저). 등록 콜백은 이미 error를 `IsError: true`로 바꾼다.
- 새 테스트 이름이 기존 테스트와 겹치지 않는다(기존 `TestHandleLogDiff_EmptyPeriod`는 빈 로그 출력 시험이라 새 검사와 부딪치지 않는다).

## 설계 검수 항목

| 항목 | 결과 |
|---|---|
| 요구사항 → 작업지시서 | FR-1·FR-2 → Task 1·2, FR-3 → Task 3(인자 10개 모두 테스트 있음), FR-4·AC-1 → Task 1 `TestToolsList_Required`(13개 표), AC-4 → Task 4. 빠진 것 없음 |
| 받아들이는 조건을 시험할 수 있나 | 모두 Mock과 in-memory 전송으로 시험할 수 있다. 위 실측으로 시험 방법이 실제로 된다는 것을 확인 |
| 문서 사이 일치 | 도구 이름, JSON 인자 이름, 필수/선택, 오류 문장, 검사 순서가 SRS·HLD·LLD·WORK_ORDER에서 같다 |
| 범위 | 요청 밖의 기능·검사·인자 없음. 공용 검사 함수, `minLength`, 공백 검사는 넣지 않았다 |
| 코드 구조 | args → handleXxx → registerXxx, `docker.Executor`/`Mock` 구조 그대로. `docker/`·`main.go`·`go.mod` 안 바뀜 |
| 비밀·개인정보 | 문서에 없음. `container_inspect` `all`의 환경 변수 출력은 이슈 #3에서 따로 다룬다 |

## 반려 사항
없음.

## 메모 (반려 아님)
- QUESTIONS 1(키가 없을 때는 SDK 프로토콜 오류)은 아직 답이 없다. 설계는 (가)로 썼고 이슈의 조건("빈 값이면 `IsError`")과 어긋나지 않는다. 사용자 승인 때 함께 확인하면 된다.
- HLD의 `server.go:397`은 `setSchema` 함수가 아니라 그 주석 줄을 가리킨다. 함수는 몇 줄 아래에 있다. 개발에는 영향이 없다.
- `verify/1_check.sh`는 저장소 루트에서 돌아야 `./tools`가 맞는다. 스크립트 첫 줄에 `cd "$(dirname "$0")/.."`를 넣으면 어디서 불러도 된다.
- `restart_service` 설명("all containers in a Compose service")과 실제 동작이 다른 점은 SRS 범위 밖 메모대로 따로 다루면 된다.
