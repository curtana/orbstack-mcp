# orbstack-mcp

Claude Code나 Cursor 같은 AI 어시스턴트가 [OrbStack](https://orbstack.dev/)의 Docker 컨테이너를 직접 다루고, 살피고, 디버깅할 수 있게 해 주는 MCP(Model Context Protocol) 서버입니다.

[공식 MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)를 사용해 Go로 만들었습니다.

## 특징

- 컨테이너 관리에 필요한 **도구 21개**
- OrbStack의 Docker 런타임에서 별도 설정 없이 동작
- Compose 프로젝트 인식(프로젝트별 묶음, 프로젝트 단위 작업)
- 안전한 실행: 명령을 `exec.CommandContext`로 실행하므로 셸 인젝션이 없음
- stdio 전송 방식이라 MCP 클라이언트에 바로 연결

## 설치

이 저장소는 [otsukatsuka/orbstack-mcp](https://github.com/otsukatsuka/orbstack-mcp)의 포크입니다. 소스에서 빌드하세요.

```bash
git clone https://github.com/curtana/orbstack-mcp.git
cd orbstack-mcp
go build -o ~/.local/bin/orbstack-mcp .
```

이 명령은 처음 설치할 때만 씁니다. 버전별 파일을 심볼릭 링크로 관리하고 있다면 실행하지 마세요. 링크를 따라가 지금 버전의 파일을 덮어씁니다. 대신 버전별 파일을 빌드한 뒤 링크를 바꾸세요(`docs/process/TEAMS.md` 참고).

모듈 경로는 아직 upstream의 것(`github.com/otsukatsuka/orbstack-mcp`)입니다. 그래서 `go install github.com/otsukatsuka/orbstack-mcp@latest`를 실행하면 이 포크의 변경이 없는 upstream 코드가 설치됩니다.

## 설정

MCP 클라이언트가 빌드한 바이너리를 가리키게 합니다(stdio 전송). 바이너리를 바꾼 뒤에는 클라이언트에서 서버를 다시 연결하세요(Claude Code: `/mcp`, Claude Desktop: 앱 재시작).

### Claude Code

```bash
claude mcp add --scope user orbstack -- ~/.local/bin/orbstack-mcp
```

서버 설정은 `~/.claude.json`에 저장됩니다. 한 프로젝트에서만 쓰려면 프로젝트 루트의 `.mcp.json` 파일에 아래와 같은 `mcpServers` 항목을 넣으세요.

### Claude Desktop

`~/Library/Application Support/Claude/claude_desktop_config.json`에 추가합니다.

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "/path/to/orbstack-mcp"
    }
  }
}
```

### Cursor

Cursor의 MCP 설정(`.cursor/mcp.json`)에 추가합니다.

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "orbstack-mcp"
    }
  }
}
```

### `container_run`의 마운트 루트

`container_run`은 서버의 환경 변수 `ORBSTACK_MCP_MOUNT_ROOTS`에 적힌 폴더 아래의 호스트 경로만 바인드 마운트합니다. 값은 `:`로 구분한 절대 경로입니다(`~`는 펼치지 않고, 심볼릭 링크는 실제 경로로 풀어서 봅니다). 설정하지 않았거나 비어 있으면 `mounts`가 있는 요청을 모두 거부합니다. 홈이나 작업 공간의 루트가 아니라 시험 전용 폴더를 쓰세요. 루트 아래에 있는 것은 비밀 파일이나 소켓까지 모두 마운트할 수 있습니다. `.secrets`, `run/secrets`, `docker.sock`(대소문자 무관), 쉼표, 줄바꿈이 들어 있는 경로는 항상 거부합니다.

Claude Code(이미 추가한 서버라면 먼저 `claude mcp remove --scope user orbstack`으로 지우거나, `~/.claude.json`의 해당 항목에 아래의 `env` 키를 추가하세요):

```bash
claude mcp add --scope user orbstack -e ORBSTACK_MCP_MOUNT_ROOTS=/Users/you/mcp-mount-test -- ~/.local/bin/orbstack-mcp
```

Claude Desktop(`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "orbstack": {
      "command": "/path/to/orbstack-mcp",
      "env": { "ORBSTACK_MCP_MOUNT_ROOTS": "/Users/you/mcp-mount-test" }
    }
  }
}
```

바꾼 뒤에는 서버를 다시 연결하세요(Claude Code: `/mcp`, Claude Desktop: 앱 재시작).

## 도구

### 기본

| 도구 | 설명 |
|------|-------------|
| `list_containers` | 컨테이너를 Compose 프로젝트별로 묶어 보여 줍니다. 프로젝트 이름으로 거를 수 있습니다. |
| `list_images` | 이미지를 ID마다 한 줄로 보여 줍니다. 모든 태그, 크기, 만든 때, 사용하는 컨테이너 수가 나옵니다. 태그 없는 이미지(`<none>:<none>`)도 포함합니다. |
| `list_networks` | 네트워크와 각 네트워크를 쓰는 컨테이너를 보여 줍니다(멈춘 컨테이너는 상태를 표시). |
| `list_volumes` | 볼륨과 각 볼륨을 쓰는 컨테이너를 보여 줍니다(멈춘 컨테이너는 상태를 표시). |
| `get_logs` | 컨테이너 로그를 가져옵니다. tail/since/until/timestamps 옵션이 있습니다. |
| `search_logs` | 로그를 정규식으로 검색합니다. 앞뒤 줄도 함께 볼 수 있습니다(`grep -C`처럼). |
| `compose_logs` | Compose 프로젝트의 모든 서비스 로그를 합쳐서 가져옵니다. 줄 앞에 서비스 이름이 붙습니다. |

### 디버그

| 도구 | 설명 |
|------|-------------|
| `container_exec` | 컨테이너 안에서 `sh -c`로 명령을 실행합니다(파이프와 리다이렉트 가능). |
| `restart_service` | 컨테이너를 재시작합니다. 제한 시간을 정할 수 있습니다. |
| `container_stats` | CPU/메모리/네트워크/블록 I/O 통계를 한 번 가져옵니다. |

### 조회와 문제 해결

| 도구 | 설명 |
|------|-------------|
| `container_inspect` | 컨테이너의 자세한 정보를 구역별로(env/ports/volumes/network/all) 보여 줍니다. `show_env_values`가 true가 아니면 환경 변수 값을 `KEY=***`로 가립니다. |
| `container_health` | 헬스 체크 설정과 최근 결과를 보여 줍니다. |
| `log_diff` | 두 기간의 로그를 비교합니다. 전에 되던 것이 안 될 때 원인을 찾는 데 씁니다. |

### Compose와 이벤트

| 도구 | 설명 |
|------|-------------|
| `compose_up` | Compose 프로젝트를 시작합니다(`build: true`면 이미지를 먼저 다시 빌드). 작업 폴더는 프로젝트의 컨테이너에서 찾고, 남은 컨테이너가 없으면(예: `compose_down` 뒤) `working_dir`로 받습니다. `files`(`-f`, 작업 폴더 기준 경로)와 `env`(compose의 `${VAR}` 치환에 쓰는 변수, 값은 출력하지 않음)로 compose 파일과 변수를 고릅니다. |
| `compose_down` | Compose 프로젝트를 내립니다. 볼륨도 지울 수 있습니다. `files`와 `env`는 `compose_up`과 같습니다. |
| `container_events` | 컨테이너 이벤트 기록을 가져옵니다(start/stop/die/restart/OOM). |

### 제어

| 도구 | 설명 |
|------|-------------|
| `container_start` | 멈춘 컨테이너 하나를 시작합니다(`docker start`). |
| `container_stop` | 실행 중인 컨테이너 하나를 멈춥니다(`docker stop`, 기본 제한 시간 10초). |
| `compose_service` | Compose 프로젝트의 서비스 하나를 `up`, `stop`, `restart`합니다. 그 서비스만 바뀝니다(up/restart에 `--no-deps`). `up`에서 `build: true`면 이미지를 먼저 다시 빌드합니다. `up`은 의존하는 서비스를 시작하지 않습니다(그 서비스도 up하거나 `compose_up`을 쓰세요). 작업 폴더를 정하는 방식과 `files`, `env`는 `compose_up`과 같습니다. |
| `container_run` | 한 번 쓰고 버리는 시험용 컨테이너를 실행합니다(`docker run --rm`). 끝날 때까지 기다려 종료 코드, stdout, stderr를 돌려줍니다(출력은 각각 16384바이트까지, `timeout`이 지나면 강제 종료). `detach: true`면 띄워 두고 `container_exec`와 `container_stop`으로 다룹니다. 네트워크는 기본이 `none`입니다. 마운트는 `ORBSTACK_MCP_MOUNT_ROOTS` 아래만 됩니다("설정" 참고). |

### OrbStack

| 도구 | 설명 |
|------|-------------|
| `orbstack_status` | 읽기 전용: `orbctl status`, OrbStack 버전, Linux 머신(`orbctl list`), `docker system df`. `orbctl`이 필요합니다(OrbStack과 함께 설치됨). |

### 인자

| 도구 | 필수 | 선택(기본값) |
|------|----------|--------------------|
| `list_containers` | — | `all` (true: 멈춘 컨테이너 포함), `project` |
| `list_images` | — | `name` (전체; `repository:tag`의 일부와 일치, 대소문자 구분) |
| `list_networks` | — | `name` (전체; 이름의 일부와 일치, 대소문자 구분) |
| `list_volumes` | — | `name` (전체; 이름의 일부와 일치, 대소문자 구분) |
| `get_logs` | `container` | `tail` (100), `since`, `until`, `timestamps` (false) |
| `search_logs` | `container`, `pattern` | `tail` (1000: 거르기 전에 가져오는 줄 수), `since`, `timestamps` (false), `context_lines` (0) |
| `compose_logs` | `project` | `tail` (100), `since`, `timestamps` (false) |
| `container_exec` | `container`, `command` | `user`, `workdir` |
| `restart_service` | `container` | `timeout` (10초) |
| `container_stats` | — | `container` (비우면 실행 중인 컨테이너 전체) |
| `container_inspect` | `container` | `section` (all), `show_env_values` (false) |
| `container_health` | `container` | — |
| `log_diff` | `container`, `period1_start`, `period1_end`, `period2_start`, `period2_end` | — |
| `compose_up` | `project` | `services` (전체), `working_dir` (컨테이너에서 찾음), `build` (false), `files` (compose 기본 파일), `env` (없음) |
| `compose_down` | `project` | `remove_volumes` (false), `files` (compose 기본 파일), `env` (없음) |
| `container_events` | — | `container`, `since` (1h), `until` (0s), `event_type` |
| `container_start` | `container` | — |
| `container_stop` | `container` | — |
| `compose_service` | `project`, `service`, `action` (`up`/`stop`/`restart`) | `working_dir` (컨테이너에서 찾음), `build` (false, `up`만), `files` (compose 기본 파일), `env` (없음) |
| `container_run` | `image` | `command` (이미지의 기본 명령), `detach` (false), `user`, `read_only` (false), `mounts` (`[{host, container, ro}]`), `env` (`{name: value}`), `network` (`none`; 또는 `bridge`), `pull` (`missing`), `name_prefix` (`omcp-run`), `timeout` (60초, `detach`와 함께 쓸 수 없음) |
| `orbstack_status` | — | — |

## 개발

### 필요한 것

- Go 1.25 이상(`go.mod`)
- Docker(OrbStack)
- `orbctl`(OrbStack에 포함, `orbstack_status`만 사용)

### 테스트

```bash
go test ./... -v
```

### 빌드

```bash
go build ./...
```

## 라이선스

Apache 2.0 - [LICENSE](LICENSE)를 보세요.
