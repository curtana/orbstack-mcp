# SRS — #50 compose_up·compose_down·compose_service에 `files`·`env`

## 목적
한 compose 파일로 계좌마다 따로 프로젝트를 띄우는 사용자 프로젝트가 있다. 셸에서는 이렇게 한다.
```
APP_ACCT=<계좌> APP_ACCT_PORT=<포트> docker compose -p <프로젝트>-<계좌> -f compose.account.yaml up -d --build
```
지금 도구는 `-f`를 줄 수 없고 docker compose 프로세스에 환경 변수를 줄 수 없어서 이 명령을 MCP로 할 수 없다. AI 클라이언트가 이 명령과, 같은 프로젝트의 내리기·서비스 하나 조작을 하게 한다.

AI 클라이언트가 이 도구로 하는 일: **조작**(Compose 프로젝트·서비스를 띄우고 멈추고 내린다). 조회·디버깅 기능은 늘지 않는다.

(문서의 변수 이름 `APP_ACCT`·`APP_ACCT_PORT`, 경로 `/srv/app`은 예시다.)

## 기능 요구
- FR-1 `compose_up`, `compose_down`, `compose_service`에 선택 인자 `files`(문자열 배열)를 둔다. 준 순서대로 `-f <경로>`를 `-p <project>` 뒤, 하위 명령(`up`/`down`/`stop`/`restart`) 앞에 넣는다.
- FR-2 `files`의 상대 경로는 작업 폴더(`working_dir`, 없으면 컨테이너 라벨로 찾은 폴더) 기준이다. 서버가 작업 폴더와 합쳐 절대 경로로 넘긴다. 절대 경로는 그대로 넘긴다.
- FR-3 세 도구에 선택 인자 `env`(객체, 이름 → 값)를 둔다. docker compose 프로세스의 환경에 `이름=값`으로 더한다. 서버 프로세스의 환경(`PATH`, `DOCKER_CONTEXT` 등)은 그대로 이어받고, 같은 이름이 있으면 `env` 값이 이긴다.
- FR-4 `env` 이름이 빈 문자열이거나 `=`를 담으면 docker를 부르지 않고 `env name "<이름>" is invalid` 오류를 돌려준다(`container_run`과 같은 검사, 근거는 HLD).
- FR-5 `files`·`env`를 안 주면 세 도구 모두 지금과 같은 docker 인자로 실행하고, 환경은 서버 환경 그대로다.
- FR-6 `compose_service`는 `action`(up/stop/restart)과 상관없이 `files`·`env`를 쓴다.
- FR-7 결과 텍스트 형식은 바꾸지 않는다. `env` 값은 결과·오류 텍스트에 서버가 넣지 않는다.

## 비기능 요구
- 경로 검사(`..`, 작업 폴더 밖, 파일 있음)를 덧붙이지 않는다. 없는 파일·잘못된 파일은 docker compose 오류가 그대로 돌아간다.
- `env`로 `DOCKER_CONTEXT`·`DOCKER_HOST`·`COMPOSE_*`처럼 docker 동작을 바꾸는 변수도 줄 수 있다. 요청이 "docker compose 프로세스 환경"이므로 막지 않는다.
- 출력과 비밀:
  - `env` 값은 AI 클라이언트가 도구 호출에 직접 쓴 값이라 이미 LLM 쪽에 있다. 서버가 결과에 다시 싣지 않는다.
  - 다만 docker compose 출력(컨테이너 이름, 경고·오류 문구)에 치환된 값이 보일 수 있고, 지금처럼 그대로 돌려준다.
  - 서버 프로세스에서 이어받은 환경 변수 값은 결과에 넣지 않는다.
  - 이번 요청의 값(계좌 이름·포트)은 비밀이 아니다. 비밀을 `env`로 넘기는 쓰임을 어떻게 다룰지는 사용자 결정(QUESTIONS Q1).

## 범위 밖
- `compose_logs`, `restart_service` 등 다른 도구의 `files`·`env`.
- `compose_down`의 `working_dir`(요청에 없음. 지금처럼 컨테이너에서 찾는다).
- `com.docker.compose.project.config_files` 라벨로 파일을 찾는 것(HLD "버린 방식").
- `--env-file`, 프로필, 경로 검사·차단.

## 받아들이는 조건
- AC-1 `compose_up {project: acct-a1, working_dir: /srv/app, files: [compose.account.yaml], env: {APP_ACCT: a1, APP_ACCT_PORT: "18080"}, build: true}`의 호출 인자가 `compose --project-directory /srv/app -p acct-a1 -f /srv/app/compose.account.yaml up -d --build`이고, 환경 추가분이 `[APP_ACCT=a1 APP_ACCT_PORT=18080]`(이름순)이다.
- AC-2 `compose_down`·`compose_service`(up/stop/restart)도 같은 `files`·`env`로 같은 위치에 `-f`를 넣고 같은 환경 추가분으로 실행한다. 작업 폴더를 컨테이너에서 찾을 때는 찾은 폴더와 합친다.
- AC-3 절대 경로 `files`는 그대로, 여러 `files`는 준 순서대로 들어간다.
- AC-4 `env` 이름이 `""` 또는 `A=B`면 docker 호출 없이 오류다.
- AC-5 결과 텍스트에 `env` 값이 없다(서버가 넣지 않는다).
- AC-6 기존 compose 테스트와 `TestToolsList_Required`가 고치지 않고 통과한다(새 인자는 required가 아니다).
- AC-7 `docker.CLI`의 새 메서드가 서버 환경을 이어받고 그 위에 더한다(같은 이름은 덮어씀).
- AC-8 README·CLAUDE.md가 코드와 맞는다. 전체 확인 명령이 통과한다.
