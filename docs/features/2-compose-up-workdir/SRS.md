# SRS — #2 compose_down 뒤에 compose_up이 항상 실패한다

## 목적
`compose_down`으로 내린 Compose 프로젝트를 `compose_up`으로 다시 올릴 수 있게 한다. 지금 `compose_up`은 작업 폴더를 프로젝트의 **남은 컨테이너** 라벨(`com.docker.compose.project.working_dir`)에서만 찾는다(`tools/compose_up_down.go` `discoverWorkDir`). `compose_down`이 컨테이너를 지우므로 그 뒤의 `compose_up`은 늘 "no containers found"로 실패한다.

AI 클라이언트가 하게 되는 일: 조작(`compose_up`). 컨테이너가 없는 프로젝트도 작업 폴더를 알려 주면 올릴 수 있다. 조회·디버깅 도구는 바뀌지 않는다.

## 현재 상태 (2026-11-28, 코드와 docker compose v5.5.0으로 확인)
- `compose_up`·`compose_down`은 `discoverWorkDir`로 찾은 폴더를 `docker compose --project-directory <dir> -p <project> …`에 넘긴다.
- `-f`가 없으면 compose는 `--project-directory` 폴더에서 compose 파일(`compose.yaml` 등)을 찾는다(HLD "docker compose 동작").
- 컨테이너가 없으면 오류 문장이 "Start the project manually first or specify the compose file path"라고 하지만, 경로를 줄 인자가 없다.

## 기능 요구
- FR-1 `compose_up`에 선택 인자 `working_dir`(문자열)를 더한다. 프로젝트의 compose 파일이 있는 폴더의 절대 경로다.
- FR-2 `working_dir`가 있으면(빈 문자열이 아니면) 컨테이너에서 찾지 않고 그 폴더로 `docker compose --project-directory <working_dir> -p <project> up -d [services…]`를 부른다.
- FR-3 `working_dir`가 없거나 `""`이면 지금처럼 컨테이너에서 찾는다. 컨테이너가 남아 있을 때의 동작(부르는 docker 인자·출력)은 그대로다.
- FR-4 `working_dir`가 없고 컨테이너도 없으면 docker compose를 부르지 않고 `IsError: true`로 돌려준다. 문장에 `no containers found`와 `working_dir`가 들어간다.
- FR-5 `project`는 필수로 둔다(#1 규칙: 필수 필드는 `omitempty` 없음, `""`는 핸들러에서 검사). `working_dir`는 선택(`omitempty`)이다.
- FR-6 `compose_down`은 인자를 바꾸지 않는다. 컨테이너가 없을 때의 오류 문장에서 할 수 없는 안내("specify the compose file path")만 뺀다.

## 비기능 요구
- 성공 출력 형식은 그대로다: `Compose project "<project>" started (workdir: <dir>)` 다음 줄에 compose 출력.
- `working_dir`는 검사하지 않는다(있는지, 절대 경로인지, compose 파일이 있는지). 틀리면 docker compose의 오류를 그대로 돌려준다(TEAMS.md 원칙).
- 비밀: 출력에 실리는 것은 지금처럼 작업 폴더 경로와 `docker compose up` 출력뿐이다. 새로 실리는 비밀은 없다.

## 범위 밖
- compose 파일 경로(`-f`)를 받아 처음부터 올리기, 기본 이름이 아닌 compose 파일, 여러 파일, `--env-file`, 서비스별 조작 등 넓은 조작 기능. 사용자가 따로 검토한다.
- `compose_down`의 `working_dir`(HLD "버린 방식", QUESTIONS.md 1).
- `working_dir`의 compose 파일 `name:`이 `project`와 다를 때 막기. `-p`가 이기므로 compose는 그 파일로 `project` 이름의 프로젝트를 올린다(HLD). 다른 프로젝트의 컨테이너는 건드리지 않는다.
- `~` 펼치기, 상대 경로를 MCP 서버 위치 말고 다른 기준으로 풀기.
- README·`CLAUDE.md`의 "12 tools"(HANDOFF대로 첫 릴리스 0단계에서 맞춘다).

## 받아들이는 조건
- AC-1 컨테이너가 없는 프로젝트를 `compose_up {project, working_dir}`로 부르면 `docker compose --project-directory <working_dir> -p <project> up -d`만 한 번 불리고(`ps`·`inspect` 없음) 성공 문장이 나온다. `services`도 지금처럼 뒤에 붙는다.
- AC-2 `working_dir` 없이 컨테이너가 남은 프로젝트를 부르면 지금과 같은 docker 인자로 불리고 같은 출력이 나온다(기존 테스트 그대로 통과).
- AC-3 `working_dir` 없이 컨테이너도 없으면 `IsError: true`이고 문장에 `no containers found`와 `working_dir`가 있다. `compose_down`의 같은 경우 문장에는 `no containers found`가 있고 `working_dir`는 없다.
- AC-4 `tools/list`에서 `compose_up`의 `required`는 `["project"]` 그대로다(`working_dir`는 선택). `tools/schema_test.go`의 기대 표는 바꾸지 않는다.
- AC-5 README의 `compose_up` 줄과 `CLAUDE.md`의 Compose project discovery 줄이 새 동작과 맞다. 전체 확인 명령이 통과한다.
