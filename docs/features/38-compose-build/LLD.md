# LLD — #38 `build` 옵션

## 1. args 구조체
`tools/compose_up_down.go` — `composeUpArgs` 끝에 더한다(선택 필드라 `omitempty`):
```go
Build bool `json:"build,omitempty" jsonschema:"rebuild images before starting (docker compose up --build) (default: false)"`
```
`tools/compose_service.go` — `composeServiceArgs` 끝에 더한다:
```go
Build bool `json:"build,omitempty" jsonschema:"rebuild the service's image before starting (--build). Only used with action up; ignored for stop and restart (default: false)"`
```
필수 필드(`project`, `service`, `action`)는 그대로다. `TestToolsList_Required` 표는 바꾸지 않는다.

## 2. 함수 (시그니처 그대로)
`func handleComposeUp(ctx context.Context, exec docker.Executor, args composeUpArgs) (string, error)`
```go
cmdArgs := []string{"compose", "--project-directory", workDir, "-p", args.Project, "up", "-d"}
if args.Build {
    cmdArgs = append(cmdArgs, "--build")
}
cmdArgs = append(cmdArgs, args.Services...)
```
`func handleComposeService(ctx context.Context, exec docker.Executor, args composeServiceArgs) (string, error)` — `case "up"`만 바꾼다:
```go
case "up":
    actionArgs = []string{"up", "-d", "--no-deps"}
    if args.Build {
        actionArgs = append(actionArgs, "--build")
    }
    actionArgs = append(actionArgs, args.Service)
```
`stop`·`restart` 분기는 `args.Build`를 읽지 않는다(HLD "고른 방식").

## 3. 실행할 docker 인자
| 호출 | 인자 (Mock 키) |
|---|---|
| compose_up, build=false | `compose --project-directory <dir> -p <p> up -d [svc...]` (지금과 같음) |
| compose_up, build=true | `compose --project-directory <dir> -p <p> up -d --build [svc...]` |
| compose_service up, build=false | `compose --project-directory <dir> -p <p> up -d --no-deps <svc>` (지금과 같음) |
| compose_service up, build=true | `compose --project-directory <dir> -p <p> up -d --no-deps --build <svc>` |
| compose_service stop/restart, build 무관 | `… stop <svc>` / `… restart --no-deps <svc>` (지금과 같음) |

`working_dir`를 안 주면 앞에 지금과 같은 `ps -a …`·`inspect …` 호출이 온다.

## 4. 실행 시간과 출력 (지금 코드의 사실, 바꾸지 않음)
- 서버에는 명령 시간 제한이 없다. `main.go`는 `context.Background()`로 서버를 돌리고, `docker/cli.go`는 받은 `ctx`로 `exec.CommandContext`만 쓴다. `tools/`도 `context.WithTimeout`을 쓰지 않는다.
- `ctx`는 SDK(go-sdk v1.9.0)가 요청마다 주는 것이다. 클라이언트가 `notifications/cancelled`를 보내거나 연결이 끊기면 취소되고, 그러면 `exec.CommandContext`가 `docker` 프로세스를 끝낸다. 클라이언트 쪽 도구 호출 시간 제한은 이 서버 밖의 설정이다.
- 두 도구 모두 `ExecCombined`를 쓴다. stdout과 stderr를 한 버퍼에 모아 명령이 끝난 뒤 한 번에 돌려준다. 중간 진행은 보내지 않는다.
- 성공: 결과 텍스트 = 지금 머리말 한 줄 + 빌드·기동 출력 전체. 자르지 않는다. 형식은 바꾸지 않는다.
  - `compose_up`: `Compose project %q started (workdir: %s)\n<출력>`
  - `compose_service`: `Compose service %q in project %q: up done (workdir: %s)\n<출력>`
- 실패(빌드 오류 포함): `compose up failed: docker compose: <exit status>: <출력 전체>`로 `IsError: true`가 된다(register가 오류를 그대로 돌려줌).

## 5. 도구 설명 (Description)
- `compose_up`: `Start a Docker Compose project with docker compose up -d (build: true adds --build to rebuild images first). The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers (pass working_dir when none remain, e.g. after compose_down).`
- `compose_service`: 지금 문장에서 `Only the given service is changed (up and restart use --no-deps).` 뒤에 ` With action up, build: true adds --build to rebuild the service's image first.`를 넣는다. 나머지 문장은 그대로.

## 6. 문서
- README `Compose & Events` 표 `compose_up` 설명 칸: ``Start a Compose project (`build: true` rebuilds images first). Discovers …`` (뒤는 그대로).
- README `Control` 표 `compose_service` 설명 칸: ``Only that service changes (`--no-deps` for up/restart).`` 뒤에 ``On `up`, `build: true` rebuilds its image first.`` 를 넣는다.
- README 인자 표:
  - `compose_up` Optional: `` `services` (all), `working_dir` (discovered from containers), `build` (false) ``
  - `compose_service` Optional: `` `working_dir` (discovered from containers), `build` (false, `up` only) ``
- `CLAUDE.md` "OrbStack and per-service control" 줄: `compose_service changes one service (`up -d --no-deps`, `stop`, `restart --no-deps`)` 뒤에 ``; `compose_up` and `compose_service` up add `--build` when `build: true` `` 를 넣는다.

## 7. 오류 처리
새 오류는 없다. 빈 필수값·알 수 없는 action·작업 폴더 찾기 실패·docker 실패는 지금 그대로다.
