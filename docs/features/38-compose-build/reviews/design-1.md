# 설계 검수 1회차 — #38 compose build

- 판정: **통과**
- 검증한 커밋: `25355e7` (설계 0d4a815 + PM 답)
- 날짜: 2026-12-09
- 검수 위치: 분리 워크트리 `.claude/worktrees/verify-38-1` (검수 뒤 삭제)

## 확인한 것

### 요구사항 → 작업지시서
| 요구 | 작업 |
|---|---|
| FR-1, AC-1 (compose_up `--build`, 서비스 앞) | Task 1: `TestHandleComposeUp_Build`, `_BuildWithServices` |
| FR-2, AC-2 (compose_service up `--no-deps --build`) | Task 2: `TestHandleComposeService_UpBuild` |
| FR-3, AC-4 (false면 인자 그대로) | Task 1·2 "existing tests pass unchanged" |
| FR-4, AC-3 (stop/restart에서 무시) | Task 2: `TestHandleComposeService_BuildIgnoredForStopRestart` |
| FR-5 (빌드 실패 오류 경로) | Task 1: `TestHandleComposeUp_BuildFails` |
| AC-5 (README·CLAUDE.md) | Task 3 |
| AC-6 (전체 확인) | Task 4 |

빠진 요구는 없다. 조건은 모두 Mock으로 시험할 수 있다(`lastCall`, `newComposeServiceMock`이 같은 패키지 테스트에 이미 있다).

### 문서끼리, 코드와
- 인자 이름 `build`(JSON), bool, 선택(`omitempty`)이 SRS·HLD·LLD·WORK_ORDER에서 같다. required 표(`TestToolsList_Required`)는 바뀌지 않는다.
- 구조가 지금 코드와 맞는다: args 구조체 필드 추가 → `handleComposeUp`/`handleComposeService` 시그니처 그대로 → register 변경 없음. `docker/`, `main.go`, `register.go`는 건드리지 않는다(도구 수 17).
- false일 때 docker 인자: LLD §2 코드는 `args.Build`가 false면 지금 배열과 같다(`up -d` + services / `up -d --no-deps <svc>`). 기존 Mock 키(`… up -d`, `… up -d --no-deps web`, `… stop web`, `… restart --no-deps web`)는 그대로 맞는다.
- FR-5·LLD §4 오류 문구: `handleComposeService`는 `compose %s failed`라 action up이면 `compose up failed: …`가 된다. `CLI.ExecCombined` 오류는 `docker compose: <err>: <출력>`이다. 둘 다 문서와 맞다.

### README·CLAUDE.md 문구
- README `Compose & Events` 표의 `compose_up` 칸 "Start a Compose project. Discovers …", `Control` 표의 `compose_service` 칸 "Only that service changes (`--no-deps` for up/restart).", 인자 표 두 줄이 지금 README와 일치해 LLD §6의 삽입 위치가 정확하다.
- CLAUDE.md 61행 "`compose_service` changes one service (`up -d --no-deps`, `stop`, `restart --no-deps`)"가 그대로 있어 삽입 위치가 맞다. 넣을 문구는 LLD §2 코드 동작과 맞다.

### LLD §4 사실 주장 (코드, go-sdk v1.9.0)
- `main.go`는 `server.Run(context.Background(), …)`, `docker/cli.go`는 `exec.CommandContext(ctx, …)`만, `tools/`에 `context.WithTimeout` 없음 — 맞다.
- 요청 ctx 취소: v1.9.0 `mcp/transport.go` `canceller.Preempt`가 `notifications/cancelled`를 받아 해당 요청을 취소하고, `internal/jsonrpc2/conn.go` `readIncoming`은 읽기가 끝나면(EOF 등) 진행 중인 요청을 모두 취소한다 — 맞다.
- `ExecCombined`는 stdout·stderr를 한 버퍼에 모아 끝난 뒤 돌려준다, 자르지 않는다 — 맞다.

### docker compose 인자 순서
`docker compose up --help`(Docker Compose v5.5.0): `Usage: docker compose up [OPTIONS] [SERVICE...]`, `--build`, `--no-deps`, `-d` 모두 있다. `up -d --build [svc…]`, `up -d --no-deps --build <svc>`는 옵션이 서비스 이름 앞이라 유효하다. 실제 프로젝트는 띄우지 않았다.

### 범위
`compose_build` 도구, `--no-cache`, `--pull`, 시간 제한, 검사 추가가 어느 문서에도 들어가 있지 않다(HLD "버린 방식"에만 언급). stop/restart + build는 무시(PM 확인)로, 새 검사를 만들지 않는다.

### 바뀌는 대상·비밀
- `--build`는 요청한 프로젝트(compose_up) 또는 그 서비스 하나(compose_service, `--no-deps`)의 이미지만 빌드한다. 요청 밖 컨테이너를 바꾸지 않는다.
- 빌드 출력 전달은 Q1에서 PM이 정했다(그대로 돌려줌). 설계 문서 변경분에서 개인 표지 패턴(`.git/info/personal-patterns`) 일치 0건.

### 기준 커밋 상태
`25355e7`에서 전체 확인 명령 통과(gofmt·vet·test).

## 메모 (반려 사유 아님)
- jsonschema 설명의 기본값 표기가 `Default: false`인데 기존 필드는 `(default: false)`다(`remove_volumes`, `show_env_values`). 맞추면 스키마가 고르다.
- QUESTIONS Q1 답에 다른 개인 저장소 이름(덩이쇠 #105)이 들어 있다. 개인 표지 패턴엔 안 걸리지만, 이 저장소 문서에 남길 필요가 없으면 빼도 된다.
- `TestHandleComposeUp_Build`가 "last call joined equals the key"를 확인할 때 `compose_service_test.go`의 `lastCall`을 그대로 쓰면 된다고 WORK_ORDER에 적어 두면 개발팀이 헬퍼를 새로 만들지 않는다.
