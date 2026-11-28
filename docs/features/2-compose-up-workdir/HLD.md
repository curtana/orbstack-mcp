# HLD — #2 compose_down 뒤에 compose_up이 항상 실패한다

## 구성 요소
- `tools/compose_up_down.go`만 바뀐다: `composeUpArgs`에 `WorkingDir`, `handleComposeUp`의 작업 폴더 고르기, `discoverWorkDir`의 "컨테이너 없음" 오류, `compose_up` 도구 설명.
- `docker/`(`Executor`, `Mock`), `main.go`, `tools/register.go`, `go.mod`는 바뀌지 않는다. 도구 수(13)도 그대로다.
- 스키마는 지금처럼 `mcp.AddTool`이 args 구조체에서 만든다.

## 데이터 흐름 (compose_up)
```
handleComposeUp
  project == ""            → error "project is required" (#1, 그대로)
  working_dir != ""        → workDir = working_dir           (docker ps·inspect 안 부름)
  working_dir == ""        → discoverWorkDir (docker ps -a → docker inspect, 그대로)
        컨테이너 없음       → error "no containers found ...; pass working_dir ..."
  → docker compose --project-directory <workDir> -p <project> up -d [services…] (ExecCombined, 그대로)
  → "Compose project %q started (workdir: %s)\n<출력>"
```
`compose_down`은 흐름이 그대로이고, 컨테이너가 없을 때의 문장만 짧아진다.

## docker compose 동작 (docker compose v5.5.0)
- 프로젝트 이름: `-p`가 가장 앞선다(`-p` > `COMPOSE_PROJECT_NAME` > 파일의 `name:` > 폴더 이름). Docker 문서 "Specify a project name"에 있고, 검증팀이 실제 실행으로도 확인했다(reviews/design-1.md). 그래서 `working_dir`의 compose 파일에 `name: q`가 있어도 `-p p`로 부르면 그 파일의 서비스를 `p` 프로젝트로 올린다. 다른 프로젝트(`q`)의 컨테이너는 건드리지 않는다.
- compose 파일 찾기: `-f` 없이 `--project-directory <dir>`만 주면 그 폴더에서 찾기 시작해 없으면 부모 폴더로 올라가며 찾는다. compose 파일이 없는 하위 폴더를 주면 부모의 compose 파일을 쓰고, 컨테이너 라벨 `working_dir`에는 준 하위 폴더가 남는다(검증팀 실행 확인, reviews/design-1.md). 프로젝트 이름은 여전히 `-p`이므로 다른 프로젝트는 건드리지 않는다. 검사는 넣지 않는다. 스크래치 폴더에서 읽기 전용 `docker compose ps -a`로 확인했다(compose 파일이 없는 다른 폴더에서 실행).
  - compose 파일이 있는 폴더 → 성공(exit 0)
  - 빈 폴더, `-p` 없음 → `no configuration file provided: not found`(exit 1)
  - `ps`는 `-p`가 있으면 파일 없이도 성공하므로, 빈 폴더·없는 폴더에서 `up`이 어떻게 실패하는지는 실행해 보지 않았다(`up`은 실행 금지). 설정을 읽어야 하므로 위와 같은 오류로 실패할 것으로 본다. 어떤 오류든 그대로 돌려준다.
- 상대 경로는 MCP 서버 프로세스의 현재 폴더 기준으로 풀리고, `~`는 펼쳐지지 않는다(셸을 거치지 않음). 그래서 설명에 "absolute path"라고 적는다.

## 선택한 방식
1. `compose_up`에 선택 인자 `working_dir`를 더한다. 이미 `--project-directory`로 넘기는 값과 같은 것이라 docker 인자 모양이 바뀌지 않는다.
2. 인자가 이긴다: `working_dir`가 있으면 찾기를 건너뛴다. 사용자가 폴더를 준 것은 그 폴더를 쓰라는 뜻이고, docker 호출이 하나로 줄며, 동작을 예측하기 쉽다. 없으면 지금 그대로 찾는다(받아들이는 조건 "지금 동작 그대로").
3. "컨테이너 없음" 오류는 `discoverWorkDir`가 sentinel 오류(`errNoProjectContainers`)를 감싸 돌려주고, `handleComposeUp`만 `errors.Is`로 알아보고 `working_dir` 안내를 붙인다. `compose_down`은 줄 수 없는 인자를 안내하지 않는다.

## 버린 방식
- compose 파일 경로(`compose_file`, `-f`)를 받기: `-f`를 주면 compose 파일 찾기·기본 작업 폴더·여러 파일 같은 문제가 따라와 넓은 조작 기능이 된다. 사용자가 따로 검토하기로 했다(SRS 범위 밖).
- 찾기를 먼저 하고 실패할 때만 `working_dir` 쓰기: 컨테이너가 남아 있으면 준 값이 조용히 무시되어 헷갈린다.
- 서버가 작업 폴더를 기억하기(`compose_down` 때 저장): 서버를 다시 띄우면 잊고, 캐시를 덧붙이지 않는다는 원칙과 어긋난다.
- `working_dir` 검사(존재·절대 경로·compose 파일·`name:` 일치): 사전 확인을 덧붙이지 않는다. docker compose 오류를 그대로 돌려준다.
- `compose_down`에도 `working_dir` 넣기: 이 버그는 `compose_up`의 문제다. 컨테이너가 없는 프로젝트의 `compose_down`은 내릴 컨테이너가 없어 할 일이 적고, 대칭만을 위한 인자는 최소 수정에서 뺀다. 남은 볼륨·네트워크 정리 같은 쓰임은 넓은 조작 기능 검토에서 본다(QUESTIONS.md 1).
- `discoverWorkDir`에 안내 문장을 인자로 넘기기: sentinel 오류 하나가 더 단순하다.

## 테스트 경계
- 핸들러 단위 테스트(`docker.NewMock()`, 키는 정확히 이어 붙인 인자). `working_dir`가 있을 때 `mock.Calls()`가 compose 호출 하나뿐인지로 "찾기를 건너뜀"을 확인한다.
- 스키마: `tools/schema_test.go`의 `required` 기대 표는 그대로(`compose_up`: `project`). `working_dir`에 `omitempty`를 빠뜨리면 이 테스트가 잡는다.
