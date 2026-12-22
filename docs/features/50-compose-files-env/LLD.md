# LLD — #50 `files`·`env`

## 1. `docker/`
`docker/executor.go` — `Executor`에 더한다(기존 세 메서드는 그대로):
```go
// ExecCombinedEnv is ExecCombined with extra environment variables ("NAME=value")
// added on top of the server's environment (os.Environ()). A later entry with the
// same name wins, so env overrides inherited values.
ExecCombinedEnv(ctx context.Context, env []string, args ...string) (string, error)
```
`docker/cli.go`:
```go
func (c *CLI) ExecCombined(ctx context.Context, args ...string) (string, error) {
	return c.ExecCombinedEnv(ctx, nil, args...)
}

func (c *CLI) ExecCombinedEnv(ctx context.Context, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, c.name, args...)
	cmd.Env = append(os.Environ(), env...)
	// 나머지는 지금 ExecCombined 본문 그대로 (combined 버퍼, 같은 오류 문구)
}
```
오류 문구는 지금과 같다: `"%s %s: %w: %s", c.name, args[0], err, combined`. env는 담지 않는다.

`docker/mock.go`:
- `Mock`에 필드 `envs [][]string`.
- `func (m *Mock) ExecCombinedEnv(ctx context.Context, env []string, args ...string) (string, error)`: `m.envs = append(m.envs, env)` 뒤 `return m.exec(args)`(같은 `On` 키, 같은 `calls` 기록).
- `func (m *Mock) Envs() [][]string`: `ExecCombinedEnv` 호출마다 받은 env를 순서대로 돌려준다(`Exec`·`ExecCombined`·`ExecResult`는 기록하지 않음).

## 2. args 구조체 (선택 필드라 `omitempty`)
세 구조체(`composeUpArgs`, `composeDownArgs`, `composeServiceArgs`) 끝에 같은 두 필드를 더한다:
```go
Files []string          `json:"files,omitempty" jsonschema:"compose files passed as -f, in this order. Relative paths are taken from the working directory (default: the compose file docker compose finds in the working directory)"`
Env   map[string]string `json:"env,omitempty" jsonschema:"environment variables (name to value) for the docker compose command itself, used for ${VAR} substitution in the compose files. Values are strings (e.g. a port as \"18080\"). Values are not echoed by this tool; do not put secrets here"`
```
필수 필드는 그대로다. `TestToolsList_Required` 표는 바꾸지 않는다.

## 3. 공용 함수 (`tools/compose_up_down.go`)
```go
// composeEnv turns env into sorted "NAME=value" entries. Returns nil for an empty map.
func composeEnv(env map[string]string) ([]string, error)
```
- 이름을 정렬한다(`sort.Strings`). 이름이 `""`이거나 `=`를 담으면 `fmt.Errorf("env name %q is invalid", name)`.
- 그 밖은 `name+"="+value`. 빈 맵·nil이면 `nil, nil`.

```go
// composeFileArgs returns "-f <path>" pairs; relative paths are joined to workDir.
func composeFileArgs(workDir string, files []string) []string
```
- 각 `f`: `filepath.IsAbs(f)`면 그대로, 아니면 `filepath.Join(workDir, f)`. 결과에 `"-f", path`를 더한다. 빈 목록이면 `nil`.
- 다른 검사는 하지 않는다(빈 문자열·없는 파일은 docker 오류로 돌아간다).

## 4. 핸들러 (시그니처 그대로)
세 핸들러 공통 순서:
1. 지금의 필수값 검사(그대로). `compose_service`는 action 분기까지 지금과 같다.
2. `env, err := composeEnv(args.Env)`; 오류면 그대로 돌려준다(docker 호출 없음).
3. 작업 폴더: 지금과 같다(`compose_down`은 늘 `discoverWorkDir`).
4. `cmdArgs := []string{"compose", "--project-directory", workDir, "-p", args.Project}` 다음에 `composeFileArgs(workDir, args.Files)...`, 그다음 하위 명령 인자(지금과 같음).
5. `exec.ExecCombinedEnv(ctx, env, cmdArgs...)`. 오류 감싸기·결과 텍스트는 지금과 같다.

## 5. 실행할 docker 인자 (Mock 키)와 환경
| 호출 | 인자 | env |
|---|---|---|
| compose_up, files·env 없음 | `compose --project-directory <dir> -p <p> up -d [--build] [svc...]` (지금과 같음) | nil |
| compose_up, files `[compose.account.yaml]`, working_dir `/srv/app` | `compose --project-directory /srv/app -p <p> -f /srv/app/compose.account.yaml up -d [--build] [svc...]` | 이름순 `NAME=value` |
| compose_down | `compose --project-directory <dir> -p <p> [-f …] down [--volumes]` | 같음 |
| compose_service up | `… -p <p> [-f …] up -d --no-deps [--build] <svc>` | 같음 |
| compose_service stop / restart | `… -p <p> [-f …] stop <svc>` / `… restart --no-deps <svc>` | 같음 |

- 여러 파일은 준 순서대로 `-f a -f b`. 절대 경로는 그대로.
- `working_dir`를 안 주면 지금과 같은 `ps -a …`·`inspect …`(`Exec`, env 없음)가 먼저 오고, 찾은 폴더와 합친다.

## 6. 출력과 오류
- 결과 텍스트는 지금과 같다(`Compose project %q started (workdir: %s)\n<출력>` 등). `files`·`env`를 머리말에 넣지 않는다.
- 새 오류: `env name "<이름>" is invalid` 하나. 그 밖(빈 필수값, 작업 폴더 찾기 실패, docker 실패)은 지금 그대로다.
- docker compose 출력은 거르지 않는다(SRS 비기능 "출력과 비밀").

## 7. 도구 설명 (Description)
세 도구 설명 끝에 같은 문장을 더한다(나머지 문장은 그대로):
` files adds -f compose files (relative paths are taken from the working directory) and env sets variables for docker compose itself (for ${VAR} in the files); pass the same files and env for the same project in compose_up, compose_down and compose_service.`

## 8. 문서
- README `Compose & Events` 표:
  - `compose_up` 설명 칸 끝에 `` `files` (`-f`, relative to the working directory) and `env` (variables for compose `${VAR}` substitution, not echoed) select the compose files and variables. ``
  - `compose_down` 설명 칸 끝에 `` Takes the same `files` and `env` as `compose_up`. ``
- README `Control` 표 `compose_service` 설명 칸 끝에 `` Takes the same `files` and `env` as `compose_up`. ``
- README 인자 표 Optional 칸 끝에 더한다:
  - `compose_up`: `` , `files` (compose's default file), `env` (none) ``
  - `compose_down`: `` , `files` (compose's default file), `env` (none) ``
  - `compose_service`: `` , `files` (compose's default file), `env` (none) ``
- `CLAUDE.md`:
  - `docker/` 패키지 문단: `Exec`·`ExecCombined`·`ExecResult` 나열에 `ExecCombinedEnv` (ExecCombined plus extra `NAME=value` env on top of `os.Environ()`)를 더하고, Mock 문장 뒤에 `` `ExecCombinedEnv` calls use the same `On` keys; `mock.Envs()` returns the env each one got. ``
  - "Compose project discovery" 줄 끝에 `` ; `compose_up`, `compose_down` and `compose_service` take `files` (`-f`, relative paths joined to the working directory) and `env` (added to the docker compose process environment, values not echoed) ``
