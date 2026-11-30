# 설계 검수 1회차 — #15 OrbStack 제어 도구 추가

- 판정: **반려** (1건)
- 검수한 커밋: `eeb22a5` (feature/15-orbstack-control)
- 날짜: 2026-12-01
- 검수 대상: `docs/features/15-orbstack-control/` SRS · HLD · LLD · WORK_ORDER · QUESTIONS
- 대조한 것: `docker/cli.go`·`executor.go`·`mock.go`, `tools/register.go`·`compose_up_down.go`(+`_test.go`)·`schema_test.go`·`container_inspect_test.go`, `main.go`, `README.md`, `CLAUDE.md`, 이 Mac의 읽기 전용 명령(`orbctl status`·`version`·`list`, `orbctl status --help`, `docker compose up|restart|stop --help`, `docker image ls`). 상태를 바꾸는 명령은 실행하지 않았다.

## 반려 사유

### R1. QUESTIONS 3의 답이 LLD·WORK_ORDER의 `compose_service` 도구 설명에 반영되지 않았다 (문서끼리 어긋나 개발을 잘못 이끈다)
- QUESTIONS.md 3 답: "(가) --no-deps를 붙인다. … 기대는 서비스가 멈춰 있어 못 뜨는 경우는 도구 설명에 적는다."
- LLD §5 Description: `Run up, stop or restart on one service of a Docker Compose project. Only the given service is changed (up and restart use --no-deps). The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers.` — 기대는 서비스가 멈춰 있으면 `up`한 서비스가 못 뜰 수 있다는 말이 없다.
- WORK_ORDER Task 5는 "Description as LLD §5"라 개발팀은 이 문장을 그대로 넣는다. 그래서 결정된 내용이 코드에 들어가지 않는다.
- 재현: `grep -n "Description" docs/features/15-orbstack-control/LLD.md`, `grep -n "depend" docs/features/15-orbstack-control/LLD.md docs/features/15-orbstack-control/WORK_ORDER.md` → 도구 설명에 해당 내용 없음.
- 기대한 결과: LLD §5 Description(과 이를 가리키는 WORK_ORDER Task 5)에 한 문장을 더한다. 예: `up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.` 원하면 README `compose_service` 행에도 같은 뜻을 짧게 적는다(선택). Task 5 테스트에 설명 문자열 검사를 더할 필요는 없다.

## 설계 검수 항목

| 항목 | 결과 |
|---|---|
| 요구사항 → 작업지시서 | FR-A1~A3 → Task 3, FR-A4 → 머리말 금지 목록, FR-B1~B4 → Task 4, FR-C1~C5 → Task 5, FR-1~3 → Task 3~5의 Change, `orbctl` 실행 → Task 1·2, AC-4 → Task 6, AC-5 → Task 7, AC-6 → Task 8(VERIFY.md 실제 확인). 빠진 것 없음 |
| 받아들이는 조건을 시험할 수 있나 | AC-1~AC-4는 Mock 둘(orb, docker)과 `connectTestClientWithOrb`로 시험된다. "부르지 않는다"는 `Mock.Calls()`(이미 있음) 길이로 본다. 등록하지 않은 키는 Mock이 오류를 내므로 멈추지 않는 구현은 테스트에서 드러난다. AC-6은 일회용 컨테이너·프로젝트로 짧게 확인 가능 |
| 이름·시그니처·필수 여부 일치 | 도구 이름 4개, 인자 `container`/`project`·`service`·`action`/`working_dir`(omitempty), `RegisterAll(server, exec, orb)`, `NewOrbctlCLI`, 핸들러 시그니처(`handleOrbstackStatus(ctx, orb, exec, args)`), 오류 문장, Mock 키, 출력 형식이 SRS·HLD·LLD·WORK_ORDER에서 같다. 위 R1 말고 어긋남 없음 |
| 범위 | A/B/C만 있다. `rm`·`prune`·`kill`·`run`, `orbctl start/stop/restart/reset/delete/config`는 범위 밖·금지 목록에만 나온다. timeout·어노테이션·사전 확인·재시도·JSON 파싱 없음. 넘치는 기능·인자 없음 |
| 요청 밖 컨테이너를 바꾸나 | 아니다. `container_start/stop`은 지정 컨테이너 하나, `compose_service`는 `up -d --no-deps`·`stop`·`restart --no-deps`로 지정 서비스만. Compose v5.5.0 도움말에서 `up`·`restart`는 `--no-deps`가 있고 `stop`은 없음을 확인(HLD와 같음). `orbstack_status`는 읽기 전용이고 `status` 실패 때 멈춰 꺼진 OrbStack에 다른 명령을 보내지 않는다 |
| 기존 규칙 | 빈 값 → docker 호출 없는 오류, 필수 필드 omitempty 없음/선택 필드 omitempty, `jsonschema` 설명이 `WORD=`로 시작하지 않음, exec 인자 배열(셸 없음), `CallToolResult{IsError: true}` — 모두 지킨다 |
| 지금 코드 구조와 맞나 | args → `handleXxx` → `registerXxx`, `docker.Executor` 그대로. `CLI`에 이름 필드만 더하고 `Executor`·`Mock`은 그대로. `RegisterAll` 호출처는 `main.go`와 `schema_test.go`의 `connectTestClient` 하나뿐이라 Task 2의 헬퍼 변경으로 기존 테스트(`TestCallTool_ContainerInspectMasksByDefault` 포함)가 그대로 돈다. `discoverWorkDir`·`errNoProjectContainers` 재사용, 발견 픽스처 키가 `compose_up_down_test.go`와 같다 |
| `orbctl` 없는 환경 | 미리 찾지 않고 `orbstack_status`만 `exec: "orbctl": executable file not found` 오류가 된다. 다른 16개 도구는 영향 없음 |
| 비밀 | 새 출력에 환경 변수 값이 실리는 길 없음. 문서·픽스처에 비밀·개인 표지 없음(`/home/user/myproject`, `abc123` 등 기존 픽스처 값) |
| 문서 갱신 | README(도구 수·표 2개·Arguments 4행·Prerequisites), CLAUDE.md(도구 수·Entry point·`docker/`·Key Design Decisions)가 Task 7에 정확한 문장으로 있다 |
| 검증 계획 | 실제 Docker 확인은 `omcp-verify-15-c` 컨테이너와 `omcp-verify-15` 프로젝트만 쓰고 끝나면 지운다. `orbctl`은 읽기만 한다 |
| WORK_ORDER만으로 구현 가능한가 | R1을 고치면 그렇다. 파일·테스트 이름·Mock 키·완료 조건이 모두 적혀 있다 |

## 실제로 본 것 (읽기 전용)
- `orbctl status` → `Running`, 종료 코드 0. `orbctl status --help`: Running 0 · Starting 2 · Stopped 1 (SRS와 같음).
- `orbctl version` → `Version:`·`Commit:` 두 줄. `orbctl list` → 출력 없음(머신 0개, FR-A2의 `No machines.` 경우).
- `docker compose up --help`에 `--no-deps`("Don't start linked services"), `restart --help`에 `--no-deps`("Don't restart dependent services"), `stop --help`에 없음.

## 메모 (반려 아님)
- 지금 이 Mac에 `alpine:latest` 이미지가 없다. VERIFY.md 실제 확인(Task 8의 `--pull never` alpine)을 하기 전에 이미지를 받아 두거나, 그때 PM이 다른 로컬 소형 이미지를 정해야 한다.
- SRS "열린 질문" 절은 여전히 "사용자 결정 필요"로 남아 있다. QUESTIONS.md처럼 답(모두 (가), PM 결정)을 한 줄 적어 두면 SRS만 읽는 사람이 헷갈리지 않는다.
- Claude 데스크톱 등이 좁은 PATH로 서버를 띄우면 `orbctl`을 못 찾을 수 있으나, `docker`와 같은 `/usr/local/bin`에 있으므로 docker 도구가 도는 환경이면 같이 찾힌다.
