# SRS — #15 OrbStack 제어 도구 추가 (상태 보기·컨테이너 start/stop·compose 서비스 단위)

## 목적
지금 도구 13개로는 컨테이너 하나를 멈추거나 시작할 수 없고, compose는 프로젝트 전체 단위(`compose_up`·`compose_down`)로만 다룬다. OrbStack 자체가 돌고 있는지도 볼 수 없다. 사용자가 승인한 범위(이슈 #15) 안에서 도구 4개를 더한다(13 → 17).

AI 클라이언트가 하게 되는 일:
- `orbstack_status`: **조회**. OrbStack이 도는지, 버전, Linux 머신 목록, Docker 디스크 사용량을 본다. 아무것도 바꾸지 않는다.
- `container_start`·`container_stop`: **조작**. 지정한 컨테이너 하나를 시작하거나 멈춘다.
- `compose_service`: **조작**. compose 프로젝트의 서비스 하나를 `up`·`stop`·`restart`한다.

## 현재 상태 (2026-12-01, 코드와 이 Mac에서 읽기 명령으로 확인)
- `docker.Executor`(`Exec`, `ExecCombined`)의 구현 `docker.CLI`는 `docker` 바이너리만 실행한다. `main.go`가 `docker.NewCLI()` 하나를 `tools.RegisterAll`에 넘긴다.
- compose 도구는 `discoverWorkDir`로 프로젝트 컨테이너의 `com.docker.compose.project.working_dir` 라벨에서 폴더를 찾고, `compose_up`은 `working_dir`이 있으면 그것을 쓴다(#2).
- `orbctl`(= `orb`) v2.2.5는 `docker`와 같은 `/usr/local/bin`에 있다(둘 다 OrbStack 앱 안 바이너리로 가는 링크).
  - `orbctl status`: `Running`을 찍고 종료 코드 0. 도움말에 따르면 `Starting`은 2, `Stopped`는 1로 끝난다.
  - `orbctl version`: `Version: …`·`Commit: …` 두 줄.
  - `orbctl list`: 머신이 없으면 아무것도 찍지 않는다. `-f json`을 받는다(머신 0개에서 `[]`).
  - `docker system df`: `TYPE TOTAL ACTIVE SIZE RECLAIMABLE` 표.
- Docker Engine/CLI 29.8.2, Docker Compose v5.5.0. `compose up`·`compose restart`는 `--no-deps`를 받고, `compose stop`은 받지 않는다(HLD "compose 서비스 범위").

## 기능 요구
### A. `orbstack_status` (읽기 전용, 인자 없음)
- FR-A1 다음을 이 순서로 실행하고 결과를 한 텍스트로 낸다: `orbctl status`, `orbctl version`, `orbctl list`, `docker system df`.
- FR-A2 머신 목록이 비면 `No machines.`이라고 쓴다.
- FR-A3 명령 하나가 실패하면 그 자리에서 멈추고 그 명령의 오류를 그대로 돌려준다(IsError). 뒤 명령은 실행하지 않는다.
  - OrbStack이 `Stopped`·`Starting`이면 `orbctl status`가 0이 아닌 코드로 끝나므로 오류가 된다. 오류 문장에 `orbctl status`가 찍은 `Stopped`·`Starting`이 들어간다(열린 질문 1).
  - `orbctl`이 없는 환경(OrbStack 없이 일반 Docker)에서는 `orbctl status`를 실행할 수 없다는 오류를 돌려준다. 다른 16개 도구는 `orbctl`을 부르지 않으므로 그대로 동작한다.
- FR-A4 OrbStack이나 머신을 시작·정지·설정하는 orbctl 명령은 부르지 않는다.

### B. `container_start`, `container_stop`
- FR-B1 `container_start`는 `docker start <container>`, `container_stop`은 `docker stop <container>`를 실행한다. 컨테이너는 하나만 받는다.
- FR-B2 `container`(필수)가 비면 docker를 부르지 않고 오류를 돌려준다(#1).
- FR-B3 docker가 실패하면(없는 컨테이너 등) 그 오류를 그대로 돌려준다. 이미 돌고 있는 컨테이너의 start, 이미 멈춘 컨테이너의 stop은 docker가 성공으로 끝내므로 성공이다.
- FR-B4 `container_stop`은 멈춤 대기 시간 인자를 두지 않는다. docker 기본값(10초)을 쓴다(열린 질문 2).

### C. `compose_service`
- FR-C1 인자: `project`(필수), `service`(필수, 하나), `action`(필수, `up`·`stop`·`restart`), `working_dir`(선택).
- FR-C2 `project`·`service`·`action`이 비거나 `action`이 셋 밖이면 docker를 부르지 않고 오류를 돌려준다.
- FR-C3 프로젝트 폴더는 `compose_up`과 같은 방식으로 정한다: `working_dir`이 있으면 그것을, 없으면 `discoverWorkDir`로 찾는다. 컨테이너가 없어 못 찾으면 `working_dir`을 넘기라는 안내를 붙인 오류를 돌려준다.
- FR-C4 지정한 서비스만 바꾼다. 실행하는 명령:
  - `up`: `docker compose --project-directory <dir> -p <project> up -d --no-deps <service>`
  - `stop`: `docker compose --project-directory <dir> -p <project> stop <service>`
  - `restart`: `docker compose --project-directory <dir> -p <project> restart --no-deps <service>`
  - `--no-deps`가 없으면 `up`은 그 서비스가 기대는 서비스까지 올리고, `restart`는 그 서비스에 기대는 서비스까지 다시 시작한다(HLD). 그래서 둘 다 `--no-deps`를 붙인다(열린 질문 3).
- FR-C5 compose 출력(stdout+stderr)을 결과 뒤에 붙인다(`compose_up`과 같음).
- FR-C6 도구 설명에 `up`은 기대는 서비스를 올리지 않아 그 서비스가 멈춰 있으면 못 뜰 수 있고, 그때는 그것도 `up`하거나 `compose_up`을 쓰라고 적는다(열린 질문 3 답).

### 공통
- FR-1 네 도구 모두 args → `handleXxx` → `registerXxx` 패턴, 텍스트 결과, 오류는 `IsError`.
- FR-2 필수 필드는 `omitempty` 없이, 선택 필드는 `omitempty`. `jsonschema` 설명은 `WORD=`로 시작하지 않는다.
- FR-3 명령은 exec 인자 배열로만 실행한다(셸 없음).

## 비기능 요구
- 비밀: 새 출력에 컨테이너 환경 변수 값이 실리는 길은 없다. 출력에 실리는 것은 OrbStack 상태·버전·커밋 해시, 머신 이름, 디스크 사용량, 컨테이너 이름, compose 진행 문장과 프로젝트 폴더 절대 경로(지금 `compose_up`·`compose_down`과 같음)다. 그래서 사용자 결정이 필요한 비밀 항목은 없다.
- 시험: `docker.Mock` 단위 테스트(orbctl도 Mock 하나로)와 짧은 실제 확인. 실제 확인에서 상태를 바꾸는 것은 일회용 컨테이너·프로젝트(`omcp-verify-15-…`)에만 한다. 이미지는 Docker 공식 `alpine:3.20`만 쓴다(미리 `docker pull alpine:3.20`, 실행은 `--pull never`). 사용자 앱 이미지는 쓰지 않는다(PM 결정).

## 범위 밖
- `rm`, `prune`, `kill`, `run`, `orbctl reset`·`delete`·`config` 변경, `orbctl start`·`stop`·`restart`(OrbStack·머신).
- 서비스 여러 개를 한 번에(`compose_up`의 `services`가 이미 함), `compose_service`의 `build`·`pull` 등 다른 action.
- 멈춤 대기 시간·신호 인자, MCP 어노테이션(`ReadOnlyHint`·`DestructiveHint`), orbctl 출력의 JSON 파싱·재구성.
- 차단·재시도·사전 확인(예: OrbStack이 꺼졌는지 먼저 보기, 컨테이너가 compose 소속인지 보기).
- `restart_service` 설명이 실제 동작과 다른 문제(HANDOFF 메모, 별도).

## 받아들이는 조건
- AC-1 `orbstack_status`: Mock(`status`→`Running`, `version`, `list`→빈 값, docker `system df`)으로 부르면 결과에 `Running`, 버전 줄, `No machines.`, df 표가 이 순서로 있다. `status`가 실패하면 오류에 그 출력(`Stopped`)이 있고 `version`·`list`·`system df`는 불리지 않는다.
- AC-2 `container_start`·`container_stop`이 정확히 `start <c>`·`stop <c>` 한 번만 부른다. 빈 `container`는 오류이고 docker 호출이 없다.
- AC-3 `compose_service`가 action마다 FR-C4의 인자 배열 그대로 부른다(`--no-deps` 포함). `working_dir`이 있으면 `ps`·`inspect`를 부르지 않는다. 빈 값·잘못된 action은 오류이고 docker 호출이 없다.
- AC-4 `tools/list`가 17개이고 `required`가 `orbstack_status`: 없음, `container_start`·`container_stop`: `container`, `compose_service`: `project`·`service`·`action`이다.
- AC-5 README(도구 수·표·인자 표), `CLAUDE.md`(도구 수, `docker/` 설명, Key Design Decisions)가 새 동작과 맞는다. 전체 확인 명령이 통과한다.
- AC-6 짧은 실제 확인: `orbstack_status`가 이 Mac에서 `Running`과 df 표를 돌려준다. 일회용 컨테이너로 `container_stop`→`container_start`가 동작한다. 일회용 compose 프로젝트(서비스 2개, 한쪽이 다른 쪽에 `depends_on`)에서 `compose_service`의 세 action이 지정한 서비스만 바꾼다.

## 열린 질문 (결정됨: 3건 모두 (가), PM 결정 2026-12-01, QUESTIONS.md)
1. **OrbStack이 꺼져 있을 때 `orbstack_status`가 오류(IsError)를 돌려도 되는가.**
   - (가) 그대로 오류로 둔다. 오류 문장에 `Stopped`·`Starting`이 들어가 LLM이 상태를 안다. 뒤 명령(`orbctl list` 등)을 부르지 않으므로 그 명령이 OrbStack을 깨울지 따질 필요도 없다. **추천, 설계는 이것으로 썼다.**
   - (나) 종료 코드 1·2를 상태로 읽어 정상 결과(`Status: Stopped`)로 낸다. 종료 코드 해석 코드와 `Executor`가 실패 때도 출력을 돌려주는 변경이 필요하다.
   - **답: (가)** 오류로 둔다(PM 결정).
2. **`container_stop`에 대기 시간(`timeout`) 인자를 둘 것인가.**
   - (가) 두지 않는다. docker 기본 10초. 요청 범위가 "start/stop"이다. **추천, 설계는 이것으로 썼다.**
   - (나) `restart_service`처럼 `timeout`(선택, 기본 10)을 둔다.
   - **답: (가)** 두지 않는다(PM 결정).
3. **`compose_service`의 `up`·`restart`에 `--no-deps`를 붙여 지정한 서비스만 바꾸는가.**
   - (가) 붙인다. 이슈의 "지정한 서비스만 바꾼다"를 그대로 따른다. 대신 기대는 서비스가 멈춰 있으면 `up`한 서비스가 제대로 못 뜰 수 있다(그때는 그 서비스도 `up`하거나 `compose_up`을 쓴다). **추천, 설계는 이것으로 썼다.**
   - (나) 붙이지 않는다. compose 기본 동작대로 `up`은 기대는 서비스를, `restart`는 기대는 쪽 서비스를 함께 바꾼다.
   - **답: (가)** 붙인다(PM 결정). 기대는 서비스가 멈춰 있으면 못 뜰 수 있다는 점은 `compose_service` 도구 설명과 README에 적는다(LLD §5·§8).
