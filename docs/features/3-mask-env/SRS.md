# SRS — #3 container_inspect가 환경 변수 값을 그대로 LLM에 보낸다

## 목적
`container_inspect`의 `section: env`와 `section: all`(기본값, #1)은 `Config.Env`를 값까지 그대로 출력한다. 도구 출력은 AI 클라이언트(와 그 제공사)로 가므로 컨테이너에 넣은 비밀번호·토큰이 대화에 실린다. 값을 기본으로 가리고, 값이 필요할 때만 인자로 켠다.

사용자 결정(2026-11-28, 이슈 #3 댓글): **(나)** 값을 기본으로 가리고 인자로 켠다. 첫 릴리스 v0.2.0에 넣는다. 이름 패턴으로 일부만 가리는 방식((다))은 고르지 않았다.

AI 클라이언트가 하게 되는 일: 조회·디버깅(`container_inspect`). 기본으로는 환경 변수 **이름**만 보고, 값이 필요하면 `show_env_values: true`로 다시 부른다. 조작 기능은 없다.

## 현재 상태 (2026-11-28, 코드와 Docker Engine 29.8.2로 확인)
- `handleContainerInspect`는 `docker inspect <container>`를 한 번 부르고, `env`는 `formatEnvSection`이 `Config.Env` 항목을 한 줄씩, `all`은 `formatAllSection`이 JSON 전체를 들여쓰기해 낸다.
- 일회용 컨테이너(`-e FOO=… -e EMPTYV= -e NOEQ`)의 `docker inspect`에서 넣은 값이 나오는 곳은 `Config.Env` 한 곳뿐이었다. `Config.Env`에는 `KEY=VALUE`, `KEY=`(빈 값), `KEY`(`=` 없음, `-e NOEQ`처럼 호스트에 없는 변수) 세 모양이 다 나온다(HLD "docker inspect 확인").

## 기능 요구
- FR-1 `container_inspect`에 선택 인자 `show_env_values`(bool)를 더한다. 없거나 `false`이면 값을 가린다. `true`이면 지금처럼 그대로 낸다.
- FR-2 가리는 모양: `=`가 있는 항목은 첫 `=` 앞의 키를 두고 뒤를 `***`로 바꾼다(`KEY=VALUE`→`KEY=***`, `KEY=`→`KEY=***`, `KEY=a=b`→`KEY=***`). `=`가 없는 항목은 값이 없으므로 그대로 둔다.
- FR-3 `section: env`에 FR-2를 적용한다. 머리 줄 `Environment Variables:`와 줄 모양(`  <항목>`)은 그대로다.
- FR-4 `section: all`(과 `section` 없음)은 JSON을 들여쓰기하기 전에 각 컨테이너의 `Config.Env`에 FR-2를 적용한다. 그 밖의 필드는 그대로다.
- FR-5 `ports`·`volumes`·`network`는 바뀌지 않는다. docker 인자(`inspect <container>`)도 그대로다.
- FR-6 `container`는 필수 그대로(#1), `show_env_values`는 선택(`omitempty`)이다.

## 비기능 요구
- 비밀: 기본 출력에 `Config.Env`의 값이 하나도 실리지 않는다. 가린 결과를 만들 수 없을 때(직렬화 실패) 원래 JSON으로 물러서지 않고 오류를 돌려준다.
- 가리기는 이름을 보지 않는다(모든 값을 같은 방식으로). 값 길이·빈 값 여부도 드러내지 않는다.
- 도구 설명과 인자 설명으로 AI 클라이언트가 `***`가 가린 값이라는 것과 켜는 법을 안다.

## 범위 밖
- `all`에서 `Config.Env` 밖에 비밀이 실릴 수 있는 곳: 명령줄(`Path`, `Args`, `Config.Cmd`, `Config.Entrypoint`), `Config.Labels`, `Config.Healthcheck`. 환경 변수가 아니고, 이번 결정은 환경 변수 값에 대한 것이다(QUESTIONS.md 1).
- 다른 도구로 새는 길: `container_exec`(`env`, `cat /proc/1/environ` 등 명령 출력), `get_logs`·`search_logs`·`compose_logs`·`log_diff`(앱이 로그에 찍은 값), `container_health`(헬스체크 명령과 출력). 이번에는 손대지 않는다.
- 이름 패턴(`TOKEN`, `PASSWORD` 등)으로 일부만 가리기((다), 고르지 않음).
- README·`CLAUDE.md`의 "12 tools"(첫 릴리스 0단계에서 맞춘다).

## 받아들이는 조건
- AC-1 `section: env`를 `show_env_values` 없이 부르면 모든 항목이 `KEY=***`(또는 `=` 없는 키 그대로)이고, 픽스처의 값(`1.25.0`, `hello`, PATH 값)이 결과에 없다.
- AC-2 `section: all`과 `section` 없음도 결과의 `Config.Env`가 가려져 있고 값이 결과 어디에도 없다. `Id` 등 다른 필드는 그대로 있다.
- AC-3 `show_env_values: true`이면 `env`·`all` 모두 지금과 같은 출력이다(`NGINX_VERSION=1.25.0`, `MY_VAR=hello`).
- AC-4 MCP로 `{"container": …, "section": "env"}`만 보내도(인자 생략) 가려진다. `tools/list`의 `container_inspect` `required`는 `["container"]` 그대로다(`tools/schema_test.go` 기대 표는 바꾸지 않는다).
- AC-5 README의 `container_inspect` 줄, `CLAUDE.md` Key Design Decisions, 도구 설명이 새 동작과 맞다. 전체 확인 명령이 통과한다.
