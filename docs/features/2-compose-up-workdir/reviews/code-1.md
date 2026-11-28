# 코드 검증 1회차 — #2 compose_up working_dir

- 판정: **통과**
- 검증한 커밋: `fd87e9a` (feature/2-compose-up-workdir)
- 날짜: 2026-11-28
- 검증 장소: 분리 워크트리 `.claude/worktrees/verify-2-1`(끝나고 삭제·`git worktree prune`), 실험은 그 밖의 임시 폴더(끝나고 삭제)

## 1. 전체 확인 명령
`test -z "$(gofmt -l .)" && go vet ./... && go test ./...` → 통과(종료 0).

## 2. `verify/2_check.sh`
종료 0. `TestHandleComposeUp_*` 6개, `TestHandleComposeDown_*` 4개, `TestToolsList_Required` 모두 PASS.

## 3. VERIFY.md 조건
| 조건 | 결과 |
|---|---|
| AC-1 `working_dir`면 `compose --project-directory … -p … up -d web` 한 번만 | 맞음. 테스트가 `mock.Calls()` 길이 1과 키를 단언. 실제 Docker에서도 컨테이너 없는 프로젝트가 올라옴(아래 5) |
| AC-2 기존 테스트 고치지 않고 통과 | 맞음. 기존 테스트 본문 변경 없음(ProjectNotFound 두 개는 단언만 덧붙임) |
| AC-3 오류 문장 | 맞음. up: `no containers found`+`working_dir`+`errors.Is`. down: `working_dir` 없음. 실제 출력도 LLD §4 표와 글자까지 같음 |
| AC-4 `required` | `tools/list`에서 `compose_up` `required: ["project"]`, `working_dir`는 선택. `schema_test.go` 변경 없음 |
| AC-5 문서 | README 102행, `CLAUDE.md` 58행, 도구 설명이 LLD §5·§7 문장과 같음 |
| 바뀌지 않아야 할 파일 | `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, `composeDownArgs` 변경 없음. `compose_down` 스키마는 `project`·`remove_volumes`뿐 |

## 4. 설계(LLD·WORK_ORDER)와 다른 곳
- 코드(args 태그, sentinel, `discoverWorkDir` 문장, `handleComposeUp` 분기, 설명)는 LLD 그대로다.
- Task 1·2의 red와 green을 한 커밋으로 묶은 것: 받아들인다. 테스트만 넣으면 `WorkingDir`·`errNoProjectContainers`가 없어 컴파일이 깨지고, 개발팀이 커밋 전에 동작 이유로 실패하는 것을 확인했다고 VERIFY.md에 적었다. 결과물과 기능에 영향이 없어 반려 사유가 아니다.

## 5. 테스트 밖 입력 — 실제 확인
임시 폴더에 빌드한 바이너리를 stdio JSON-RPC로 한 세션 동안 열어 두고, 일회용 프로젝트 `omcp-verify-2-p`(alpine, `pull_policy: never`, `sleep 300`)로 확인했다.

| 순서 | 호출 | 결과 |
|---|---|---|
| 1 | `compose_up {project, working_dir}` (처음부터) | 성공. 네트워크·컨테이너 생성, `started (workdir: …)` |
| 2 | `compose_down {project}` | 성공. 컨테이너·네트워크 삭제 |
| 3 | `compose_up {project}` | `isError: true`, `no containers found …; pass working_dir (…) to start it` |
| 4 | `compose_up {project, working_dir}` | 성공. 다시 올라옴 (버그 고쳐짐) |
| 5 | `compose_up {project}` (컨테이너 있음) | 기존 찾기 경로로 성공, `Running` |
| 6 | `compose_up` compose 파일 없는 폴더 / 상대 경로 | `compose up failed: … no configuration file provided: not found` (docker 오류 그대로) |
| 7 | `compose_up {project: "", working_dir}` | `project is required` |
| 8 | `compose_down` 두 번(두 번째는 컨테이너 없음) | 두 번째는 `no containers found …: cannot determine working directory`, `working_dir` 안내 없음 |

끝난 뒤 `omcp-verify-2-*` 컨테이너·네트워크·볼륨이 남지 않았음을 확인했다. 사용자의 프로젝트·컨테이너는 건드리지 않았다.

## 6. 비밀·개인정보
바뀐 줄(`8a3e5d0^..fd87e9a`)에 `.git/info/personal-patterns` 항목과 일반 비밀 패턴(키·토큰·개인 키·`/Users/` 경로) 걸림 없음. 도구 출력은 작업 폴더 경로와 compose 출력뿐으로 SRS 비기능 요구와 같다.

## 메모 (반려 아님)
- `tools/list`는 도구 13개인데 README·`CLAUDE.md`는 "12 tools"라고 한다. SRS 범위 밖으로 정했으니 첫 릴리스 0단계에서 맞추면 된다.
- 상대 경로 `working_dir`는 MCP 서버 프로세스의 현재 폴더 기준으로 풀린다. 설명에 "absolute path"라고 적혀 있어 충분하다.
