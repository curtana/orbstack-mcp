# CLAUDE.md

이 파일은 Claude Code(claude.ai/code)가 이 저장소의 코드로 일할 때 따를 안내다.

## 프로젝트 개요

orbstack-mcp는 AI 어시스턴트가 Docker 컨테이너를 다루고, 살피고, 디버깅할 수 있게 해 주는 OrbStack용 MCP(Model Context Protocol) 서버다. Go로 만들었다. [공식 MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)(`mcp` 패키지)를 쓰고, MCP stdio 전송으로 도구 21개를 제공한다.

## 일하는 방식

`docs/process/TEAMS.md`를 따른다: PM 세션 + `.claude/agents/`의 `designer`/`developer`/`verifier`/`deployer` 에이전트, Git Flow(`feature/<이슈>-<이름>` → `develop` → `release/X.Y.Z` → `main`), 기능 문서는 `docs/features/<이슈>-<이름>/`, 작업 로그는 `scripts/worklog.sh`, 릴리스 전 확인은 `scripts/release_check.sh`. `docs/HANDOFF.md`부터 읽는다. 이 저장소는 포크이므로 `gh`에는 항상 `--repo curtana/orbstack-mcp`를 붙인다. 운영은 `~/.local/bin/orbstack-mcp`이고, 버전별 바이너리 `orbstack-mcp-X.Y.Z`를 가리키는 심볼릭 링크다.

전체 확인(모든 팀): `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

## 빌드와 테스트 명령

```bash
go build ./...                    # 모든 패키지 빌드
go build -o orbstack-mcp .       # 바이너리 빌드
go test ./... -v                  # 모든 테스트 실행
go test ./tools -v -run TestName # 테스트 하나만 실행
```

Go 버전: 1.25 이상(go.mod). 툴체인은 `.tool-versions`로 관리한다.

## 구조

세 층으로 되어 있다.

```
main.go → mcp.Server (stdio 전송)
  ↓
tools/  → 도구 핸들러 21개 + 등록
  ↓
docker/ → Executor 인터페이스 (CLI 구현 + 테스트용 Mock)
```

**시작점**(`main.go`): `mcp.Server`를 만들고, docker용(`docker.NewCLI`)과 orbctl용(`docker.NewOrbctlCLI`) `docker.CLI` 실행기를 넣고, `tools.RegisterAll()`로 모든 도구를 등록한 뒤 stdio 전송을 실행한다.

**`docker/` 패키지**: `Executor` 인터페이스를 정의한다. 메서드는 `Exec`(stdout), `ExecCombined`(stdout+stderr), `ExecCombinedEnv`(ExecCombined에 더해 `os.Environ()` 위에 추가 `NAME=value` 환경 변수), `ExecResult`(stdout, stderr, 종료 코드를 따로 돌려줌. 0이 아닌 종료 코드는 오류가 아니다)다. `CLI`는 `exec.CommandContext`를 쓰는 실제 구현이다. `Mock`은 테스트용이며, 예상하는 명령→출력 쌍을 `mock.On("args", output, err)`로 등록한다. `ExecResult`의 응답은 `mock.OnResult("args", docker.Result{…}, err)`로 등록한다. `ExecCombinedEnv` 호출도 같은 `On` 키를 쓰고, 호출마다 받은 환경 변수는 `mock.Envs()`가 돌려준다. `CLI`는 만들 때 정한 바이너리(`docker` 또는 `orbctl`)를 실행한다. 테스트에서는 각각 별도의 `Mock`을 쓴다.

**`tools/` 패키지**: 도구 파일은 모두 같은 형태를 따른다.
1. `xxxArgs` 구조체와 `json` + `jsonschema` 태그(스키마는 구조체 태그에서 자동 생성)
2. `handleXxx(ctx, exec, args) (string, error)` — 순수 로직. Mock 실행기로 테스트할 수 있다
3. `registerXxx(server, exec)` — `mcp.AddTool`로 핸들러를 MCP 서버에 연결한다

모든 도구는 텍스트를 돌려준다(구조화된 데이터가 아니다). 등록 함수는 핸들러의 오류를 그대로 돌려주고(`return nil, nil, err`), SDK가 그것을 `IsError: true`이고 오류 글이 유일한 `TextContent`인 `CallToolResult`로 바꾼다.

## 새 도구 추가

1. args 구조체 → 핸들러 → 등록 형태에 맞춰 `tools/new_tool.go`를 만든다
2. `docker.NewMock()`과 `mock.On()`을 써서 `tools/new_tool_test.go`를 만든다
3. `tools/register.go`에 `registerNewTool(server, exec)` 호출을 넣는다

## 주요 설계 결정

- **Docker 명령은 인자를 명시한 `exec.CommandContext`로 실행한다** — 셸이 해석하지 않으므로 인젝션에 안전하다
- **Compose 프로젝트 찾기**: 도구는 컨테이너 라벨 `com.docker.compose.project.working_dir`로 작업 폴더를 찾는다. `compose_up`과 `compose_service`는 `working_dir`를 직접 받을 수도 있어(찾기 대신 사용) 컨테이너가 없는 프로젝트도 시작할 수 있다. `compose_up`, `compose_down`, `compose_service`는 `files`(`-f`, 상대 경로는 작업 폴더에 붙임)와 `env`(docker compose 프로세스의 환경에 추가, 값은 출력하지 않음)를 받는다
- **환경 변수 값은 기본으로 가린다**: `container_inspect`는 env와 all 구역에서 `Config.Env`를 `KEY=***`로 보여 준다(도구 출력은 LLM으로 간다). `show_env_values: true`면 값을 보여 준다
- **로그에는 `ExecCombined`**: `docker logs`는 stderr에 쓰므로 로그 관련 도구는 `ExecCombined`를 쓴다
- **OrbStack과 서비스 단위 제어**: `orbstack_status`는 읽기 전용이고 처음 실패한 명령에서 멈춘다(예: `orbctl status`가 `Stopped`를 출력). `container_start`/`container_stop`은 컨테이너 하나를 바꾼다. `compose_service`는 서비스 하나를 바꾼다(`up -d --no-deps`, `stop`, `restart --no-deps`). `compose_up`과 `compose_service`의 up은 `build: true`면 `--build`를 붙인다
- **Mock의 키는 인자를 이은 문자열**: `docker.Mock`은 `strings.Join(args, " ")`를 키로 쓴다 — 테스트에 등록하는 인자 문자열이 정확히 같아야 한다
- **입력 검증 오류는 도구 결과다**: go-sdk v1.5.0부터 필수 키가 없거나 인자 타입이 틀리면 SDK의 `validating "arguments": …` 글과 함께 `IsError: true`를 돌려준다(JSON-RPC -32602가 아니다). 비어 있는 필수 값은 핸들러가 자체 메시지로 거부한다
- **`container_run`은 한 번 쓰고 버리는 시험용 실행기다**: 항상 `docker run --rm`이고 이름은 `<name_prefix>-<8 hex>`로 만든다. 네트워크는 `bridge`가 아니면 `none`이다. privileged/cap/포트/호스트 네트워크 인자는 없다. 바인드 마운트는 `ORBSTACK_MCP_MOUNT_ROOTS` 아래만 된다(`filepath.EvalSymlinks`로 푼 실제 경로 기준. `.secrets`, `run/secrets`, `docker.sock`은 대소문자와 상관없이 거부, `,`와 줄바꿈도 거부). 기다리는 모드는 종료 코드와 각각 16384바이트에서 자른 stdout/stderr를 돌려주고, 제한 시간(기본 60초)이 지나면 이름으로 컨테이너를 강제 종료한다. 종료 코드 125(docker 자체의 실패)는 오류다. `detach`로 띄운 것은 `container_exec`/`container_stop`으로 다룬다
- **이미지/네트워크/볼륨 목록은 읽기 전용이다**: `list_images`는 `docker images -a`의 줄을 ID로 묶고 docker의 `Containers` 수를 쓴다. `list_networks`/`list_volumes`는 이름을 `docker ps -a --no-trunc`의 `Networks`/`Mounts`와 맞춘다(`--no-trunc`가 없으면 긴 볼륨 이름이 잘려 쓰지 않는 것처럼 보인다). 명령, 라벨, 호스트 마운트 경로는 출력하지 않는다
