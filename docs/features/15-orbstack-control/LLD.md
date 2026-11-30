# LLD — #15 OrbStack 제어 도구 추가

바꾸는 파일:
- `docker/cli.go`, 새 `docker/cli_test.go`, `docker/executor.go`(주석만)
- `main.go`, `tools/register.go`
- 새 `tools/orbstack_status.go`·`_test.go`, `tools/container_start_stop.go`·`_test.go`, `tools/compose_service.go`·`_test.go`
- `tools/schema_test.go`, `README.md`, `CLAUDE.md`
- 바꾸지 않는 것: `docker/mock.go`, 기존 13개 도구 파일과 그 테스트, `go.mod`.

## 1. `docker/cli.go`
```go
// CLI implements Executor by running a command-line binary (docker or orbctl).
type CLI struct {
	name string
}

// NewCLI returns an Executor that runs the docker binary.
func NewCLI() *CLI { return &CLI{name: "docker"} }

// NewOrbctlCLI returns an Executor that runs the orbctl binary (OrbStack).
func NewOrbctlCLI() *CLI { return &CLI{name: "orbctl"} }
```
- `Exec`·`ExecCombined`: `exec.CommandContext(ctx, c.name, args...)`. 오류 문장의 앞 `docker`를 `c.name`으로 바꾼다: `fmt.Errorf("%s %s: %w: %s", c.name, args[0], err, stderr.String())` (`ExecCombined`는 `combined.String()`). docker의 오류 문장은 지금과 같다.
- `docker/executor.go`: 인터페이스는 그대로. 주석의 `"docker <args>"`를 `"<binary> <args>"`로 고친다.

## 2. `main.go`, `tools/register.go`
```go
// main.go
exec := docker.NewCLI()
orb := docker.NewOrbctlCLI()
tools.RegisterAll(server, exec, orb)

// tools/register.go
// RegisterAll registers all OrbStack MCP tools on the server.
// exec runs docker; orb runs orbctl (used only by orbstack_status).
func RegisterAll(server *mcp.Server, exec, orb docker.Executor) {
	... // 기존 12줄 그대로
	registerOrbstackStatus(server, orb, exec)
	registerContainerStartStop(server, exec)
	registerComposeService(server, exec)
}
```

## 3. `tools/orbstack_status.go`
```go
type orbstackStatusArgs struct{}

func handleOrbstackStatus(ctx context.Context, orb, exec docker.Executor, args orbstackStatusArgs) (string, error)
func registerOrbstackStatus(server *mcp.Server, orb, exec docker.Executor)
```
| 순서 | 호출 | Mock 키 | 실패 때 오류 |
|---|---|---|---|
| 1 | `orb.ExecCombined(ctx, "status")` | orb `status` | `orbctl status failed: %w` |
| 2 | `orb.Exec(ctx, "version")` | orb `version` | `orbctl version failed: %w` |
| 3 | `orb.Exec(ctx, "list")` | orb `list` | `orbctl list failed: %w` |
| 4 | `exec.Exec(ctx, "system", "df")` | docker `system df` | `docker system df failed: %w` |

- 실패하면 바로 돌려준다. 뒤 호출은 하지 않는다.
- 출력마다 `strings.TrimSpace`. 3의 결과가 빈 문자열이면 `No machines.`.
- 출력(`fmt.Sprintf`):
```
Status: <status>

Version:
<version>

Machines:
<list 또는 No machines.>

Docker disk usage:
<system df>
```
(끝에 줄바꿈 하나.) 형식 문자열: `"Status: %s\n\nVersion:\n%s\n\nMachines:\n%s\n\nDocker disk usage:\n%s\n"`.
- Description: `Show OrbStack status (orbctl status), OrbStack version, Linux machines (orbctl list) and Docker disk usage (docker system df). Read-only. Fails with the orbctl status output (e.g. Stopped) if OrbStack is not running, and fails if orbctl is not installed.`
- 오류는 기존 도구처럼 `CallToolResult{IsError: true}`로 싼다.

## 4. `tools/container_start_stop.go`
```go
type containerStartStopArgs struct {
	Container string `json:"container" jsonschema:"container name or ID"`
}

func handleContainerStart(ctx context.Context, exec docker.Executor, args containerStartStopArgs) (string, error)
func handleContainerStop(ctx context.Context, exec docker.Executor, args containerStartStopArgs) (string, error)
func registerContainerStartStop(server *mcp.Server, exec docker.Executor) // 두 도구를 등록
```
| 도구 | 빈 값 오류 | 인자 배열 | 실패 오류 | 성공 결과 |
|---|---|---|---|---|
| `container_start` | `container name or ID is required` | `["start", <container>]` | `start failed: %w` | `Started container <container>` |
| `container_stop` | `container name or ID is required` | `["stop", <container>]` | `stop failed: %w` | `Stopped container <container>` |

- `exec.Exec`를 쓴다(docker는 stdout에 이름만 찍음, 결과에 넣지 않는다).
- Description:
  - `container_start`: `Start one stopped container with docker start. Only the given container is started.`
  - `container_stop`: `Stop one running container with docker stop (docker default timeout of 10 seconds). Only the given container is stopped.`

## 5. `tools/compose_service.go`
```go
type composeServiceArgs struct {
	Project    string `json:"project" jsonschema:"Compose project name"`
	Service    string `json:"service" jsonschema:"name of the one Compose service to change (other services are not changed)"`
	Action     string `json:"action" jsonschema:"what to do with the service: up, stop or restart"`
	WorkingDir string `json:"working_dir,omitempty" jsonschema:"absolute path of the project directory containing the compose file. Use when the project has no containers. If set, the directory is not looked up from containers"`
}

func handleComposeService(ctx context.Context, exec docker.Executor, args composeServiceArgs) (string, error)
func registerComposeService(server *mcp.Server, exec docker.Executor)
```
검사(이 순서, 실패하면 docker를 부르지 않는다):
1. `Project == ""` → `project is required`
2. `Service == ""` → `service is required`
3. `Action == ""` → `action is required (up, stop or restart)`
4. `Action`이 `up`·`stop`·`restart`가 아님 → `fmt.Errorf("unknown action %q: must be up, stop or restart", args.Action)` (대소문자 그대로 비교)

폴더:
```go
workDir := args.WorkingDir
if workDir == "" {
	workDir, err = discoverWorkDir(ctx, exec, args.Project)
	if err != nil {
		if errors.Is(err, errNoProjectContainers) {
			return "", fmt.Errorf("%w; pass working_dir (absolute path of the directory containing the compose file)", err)
		}
		return "", err
	}
}
```
인자 배열 (`base := ["compose", "--project-directory", workDir, "-p", project]` 뒤에):
| action | 붙는 인자 | 예 (Mock 키) |
|---|---|---|
| `up` | `up -d --no-deps <service>` | `compose --project-directory /home/user/myproject -p myproject up -d --no-deps web` |
| `stop` | `stop <service>` | `compose --project-directory /home/user/myproject -p myproject stop web` |
| `restart` | `restart --no-deps <service>` | `compose --project-directory /home/user/myproject -p myproject restart --no-deps web` |

- `exec.ExecCombined`(compose 진행 문장은 stderr). 실패 → `fmt.Errorf("compose %s failed: %w", args.Action, err)`.
- 성공 결과: `fmt.Sprintf("Compose service %q in project %q: %s done (workdir: %s)\n%s", service, project, action, workDir, output)`.
- Description: `Run up, stop or restart on one service of a Docker Compose project. Only the given service is changed (up and restart use --no-deps). The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers. up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.`

## 6. 오류 처리 요약
모든 새 핸들러는 Go `error`를 돌려주고, 등록 콜백이 기존 도구처럼 `CallToolResult{Content: TextContent(err.Error()), IsError: true}`로 바꾼다. 재시도·사전 확인은 없다. `orbctl`이 없으면 `orbctl status failed: orbctl status: exec: "orbctl": executable file not found in $PATH: `처럼 나온다.

## 7. 테스트
### `docker/cli_test.go` (새, package `docker`)
- `TestNewCLINames`: `NewCLI().name == "docker"`, `NewOrbctlCLI().name == "orbctl"`.
- `TestCLIExec_MissingBinaryNamedInError`: `c := &CLI{name: "omcp-missing-binary-15"}`; `c.Exec(ctx, "status")`와 `c.ExecCombined(ctx, "status")` 둘 다 오류이고 오류 문장에 `omcp-missing-binary-15 status`가 있다.

### `tools/orbstack_status_test.go`
공통 픽스처: `orb := docker.NewMock()`, `dk := docker.NewMock()`.
- `TestHandleOrbstackStatus_Running`: `orb.On("status", "Running\n", nil)`, `orb.On("version", "Version: 2.2.5 (2020500)\nCommit: abc123 (v2.2.5)\n", nil)`, `orb.On("list", "", nil)`, `dk.On("system df", "TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE\nImages          16        16        10.52GB   0B (0%)\n", nil)`. 결과에 `Status: Running`, `Version: 2.2.5`, `No machines.`, `Docker disk usage:`, `Images` 가 있고, 이 순서다(`strings.Index` 비교).
- `TestHandleOrbstackStatus_WithMachines`: 위와 같되 `orb.On("list", "ubuntu  running  ubuntu  noble  arm64\n", nil)`. 결과에 `ubuntu  running`이 있고 `No machines.`가 없다.
- `TestHandleOrbstackStatus_Stopped`: `orb.On("status", "", fmt.Errorf("orbctl status: exit status 1: Stopped\n"))`만 등록. 오류이고 문장에 `orbctl status failed`와 `Stopped`가 있다. `len(orb.Calls()) == 1`, `len(dk.Calls()) == 0`.
- `TestHandleOrbstackStatus_VersionFails`: `status` 성공, `version`은 `fmt.Errorf("boom")`. 오류에 `orbctl version failed`; `list`·`system df` 호출 없음(`len(orb.Calls()) == 2`, `len(dk.Calls()) == 0`).
- `TestHandleOrbstackStatus_DiskUsageFails`: orb 셋 성공, `dk.On("system df", "", fmt.Errorf("boom"))`. 오류에 `docker system df failed`.

### `tools/container_start_stop_test.go`
- `TestHandleContainerStart`: `mock.On("start web", "web\n", nil)`. 결과 `Started container web`, `mock.Calls()`가 `[["start","web"]]` 하나.
- `TestHandleContainerStop`: `mock.On("stop web", "web\n", nil)`. 결과 `Stopped container web`, 호출 하나.
- `TestHandleContainerStart_Empty`·`TestHandleContainerStop_Empty`: `Container: ""` → 오류 `container name or ID is required`, 호출 없음.
- `TestHandleContainerStart_Error`·`TestHandleContainerStop_Error`: `mock.On("start ghost", "", fmt.Errorf("docker start: exit status 1: Error response from daemon: No such container: ghost"))`(stop도 같은 모양). 오류에 `start failed`(`stop failed`)와 `No such container: ghost`.

### `tools/compose_service_test.go`
발견 픽스처(`compose_up_down_test.go`와 같은 값):
```go
mock.On(`ps -a --format {{json .}} --filter label=com.docker.compose.project=myproject`, `{"ID":"abc123","Names":"myproject-web-1","State":"running","Status":"Up 2 hours","Labels":"com.docker.compose.project=myproject"}`, nil)
mock.On(`inspect --format {{index .Config.Labels "com.docker.compose.project.working_dir"}} abc123`, "/home/user/myproject\n", nil)
```
- `TestHandleComposeService_Up`: + `mock.On("compose --project-directory /home/user/myproject -p myproject up -d --no-deps web", "Container myproject-web-1 Started\n", nil)`. 결과에 `Compose service "web" in project "myproject": up done (workdir: /home/user/myproject)`와 `Container myproject-web-1 Started`. 마지막 호출 인자가 위 키와 같다.
- `TestHandleComposeService_Stop`: 키 `compose --project-directory /home/user/myproject -p myproject stop web`. 결과에 `stop done`.
- `TestHandleComposeService_Restart`: 키 `compose --project-directory /home/user/myproject -p myproject restart --no-deps web`. 결과에 `restart done`.
- `TestHandleComposeService_WorkingDir`: 발견 픽스처 없이 `mock.On("compose --project-directory /srv/app -p myproject up -d --no-deps web", "", nil)`, `WorkingDir: "/srv/app"`. 성공, `mock.Calls()` 하나(`ps`·`inspect` 없음).
- `TestHandleComposeService_Validation`(표): `{Service:"web",Action:"up"}`→`project is required`; `{Project:"myproject",Action:"up"}`→`service is required`; `{Project:"myproject",Service:"web"}`→`action is required`; `{Project:"myproject",Service:"web",Action:"down"}`→`unknown action "down"`; `Action:"Up"`→`unknown action "Up"`. 모두 호출 없음.
- `TestHandleComposeService_NoContainers`: `ps` 키(project `ghost`)가 `""`. 오류에 `no containers found`와 `pass working_dir`.
- `TestHandleComposeService_ComposeFails`: `stop` 키가 `fmt.Errorf("boom")` → 오류에 `compose stop failed`.

### `tools/schema_test.go`
- `connectTestClient(t, mock)`는 그대로 두고 안에서 `connectTestClientWithOrb(t, mock, docker.NewMock())`를 부른다. 새 `connectTestClientWithOrb(t *testing.T, mock, orb *docker.Mock) *mcp.ClientSession`가 `RegisterAll(server, mock, orb)`를 한다.
- `TestToolsList_Required` 기대 표에 더한다: `"orbstack_status": nil`, `"container_start": {"container"}`, `"container_stop": {"container"}`, `"compose_service": {"project", "service", "action"}`. (도구 수 17은 표 길이로 확인된다.)
- 새 `TestCallTool_OrbstackStatus`: orb Mock에 `status`·`version`·`list`, docker Mock에 `system df` 등록, `connectTestClientWithOrb`, `CallTool{Name: "orbstack_status", Arguments: map[string]any{}}` → `IsError` 거짓, 첫 `TextContent`에 `Status: Running`.

## 8. 문서 (같은 PR)
- `README.md`
  - Features: `**13 tools**` → `**17 tools**`.
  - Tools에 새 절 두 개(`### Compose & Events` 다음):
    ```
    ### Control

    | Tool | Description |
    |------|-------------|
    | `container_start` | Start one stopped container (`docker start`). |
    | `container_stop` | Stop one running container (`docker stop`, default 10s timeout). |
    | `compose_service` | `up`, `stop` or `restart` one service of a Compose project. Only that service changes (`--no-deps` for up/restart). `up` does not start the services it depends on (up them too or use `compose_up`). Working directory as in `compose_up`. |

    ### OrbStack

    | Tool | Description |
    |------|-------------|
    | `orbstack_status` | Read-only: `orbctl status`, OrbStack version, Linux machines (`orbctl list`), `docker system df`. Needs `orbctl` (installed with OrbStack). |
    ```
  - Arguments 표 끝에 네 줄:
    - `| `container_start` | `container` | — |`
    - `| `container_stop` | `container` | — |`
    - `| `compose_service` | `project`, `service`, `action` (`up`/`stop`/`restart`) | `working_dir` (discovered from containers) |`
    - `| `orbstack_status` | — | — |`
  - Prerequisites: `- Docker (via OrbStack)` 다음에 `- `orbctl` (comes with OrbStack; used only by `orbstack_status`)`.
- `CLAUDE.md`
  - Project Overview `exposes 13 tools` → `exposes 17 tools`, Architecture 그림 `13 tool handlers` → `17 tool handlers`.
  - Entry point 문장: `Creates `mcp.Server`, injects the `docker.CLI` executors for docker (`docker.NewCLI`) and orbctl (`docker.NewOrbctlCLI`), registers all tools via `tools.RegisterAll()`, runs stdio transport.`
  - `docker/` package 문장 끝에: ``CLI` runs the binary it was created for (`docker` or `orbctl`); tests use a separate `Mock` for each.`
  - Key Design Decisions에 한 줄: `- **OrbStack and per-service control**: `orbstack_status` is read-only and stops at the first failing command (e.g. `orbctl status` prints `Stopped`); `container_start`/`container_stop` change one container; `compose_service` changes one service (`up -d --no-deps`, `stop`, `restart --no-deps`)`
- 개발팀은 `docs/features/15-orbstack-control/VERIFY.md`와 `verify/15_check.sh`를 쓴다.
