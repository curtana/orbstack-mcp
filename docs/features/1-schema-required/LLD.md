# LLD — #1 도구 스키마의 필수 필드가 설명과 다르다

함수 시그니처, 등록 콜백, docker 인자 배열, 출력 형식은 모두 그대로다. 아래만 바꾼다.

## 1. 선택 인자에 `omitempty`

`tools/container_stats.go`
```go
type containerStatsArgs struct {
	Container string `json:"container,omitempty" jsonschema:"container name or ID (if empty returns all containers)"`
}
```

`tools/container_inspect.go` (`container`는 필수로 둔다)
```go
type containerInspectArgs struct {
	Container string `json:"container" jsonschema:"container name or ID to inspect"`
	Section   string `json:"section,omitempty" jsonschema:"section to display: env ports volumes network all (default: all)"`
}
```
핸들러는 바꾸지 않는다. `container_stats`는 `args.Container == ""`이면 `docker stats --no-stream --format {{json .}}`(컨테이너 인자 없음), `container_inspect`는 `section == ""`이면 `"all"`을 이미 쓴다.

## 2. 필수 인자 빈 값 검사

각 `handleXxx`의 맨 앞(어떤 `exec` 호출보다 먼저)에 넣는다. 오류 문장은 기존 핸들러와 같은 모양이다. 여러 개가 비면 아래 순서로 처음 것 하나만 돌려준다.

| 파일 · 함수 | 검사 순서와 오류 문장 |
|---|---|
| `tools/restart_service.go` `handleRestartService` | `Container` → `container name or ID is required` |
| `tools/container_exec.go` `handleContainerExec` | `Container` → `container name or ID is required`; `Command` → `command is required` |
| `tools/log_diff.go` `handleLogDiff` | `Container` → `container name or ID is required`; `Period1Start` → `period1_start is required`; `Period1End` → `period1_end is required`; `Period2Start` → `period2_start is required`; `Period2End` → `period2_end is required` |
| `tools/compose_logs.go` `handleComposeLogs` | `Project` → `project is required` |
| `tools/compose_up_down.go` `handleComposeUp` | `Project` → `project is required` |
| `tools/compose_up_down.go` `handleComposeDown` | `Project` → `project is required` |

모양:
```go
if args.Container == "" {
	return "", fmt.Errorf("container name or ID is required")
}
```
비교는 `== ""`만 한다(공백 제거 없음). `discoverWorkDir`는 바꾸지 않는다.

## 3. 오류 처리
- 빈 값: 핸들러 error → 기존 등록 콜백이 `CallToolResult{IsError: true, Content: [TextContent{err.Error()}]}`로 돌려준다.
- 키 없음: SDK가 JSON-RPC `-32602`로 돌려준다(바꾸지 않음). 메시지 예: `invalid params: validating "arguments": validating root: required: missing properties: ["project"]`. → **#8(go-sdk v1.8.0)부터**: SDK가 키 없음도 `CallToolResult{IsError: true}`로 돌려준다. 텍스트는 `validating "arguments": validating root: required: missing properties: [...]`(앞머리 `invalid params: ` 없음). 자세한 것은 `docs/features/8-sdk-upgrade/`.

## 4. 테스트
- 빈 값(각 도구 테스트 파일): `docker.NewMock()`에 아무것도 등록하지 않는다. 인자는 검사할 필드만 `""`이고 앞 필드는 채운다. 단언: error가 nil이 아님, `err.Error()`에 위 문장이 들어 있음, `len(mock.Calls()) == 0`.
- 스키마·호출(새 파일 `tools/schema_test.go`): `mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)` → `RegisterAll(server, mock)` → `mcp.NewInMemoryTransports()`로 서버 `Connect`/`Run`과 클라이언트 `Connect` → `ListTools`.
  - 각 도구 `InputSchema`를 JSON으로 바꿔 `required`를 읽고(없으면 빈 목록), 아래 기대값과 순서 무시하고 비교한다. 도구 수 13개도 확인한다.

| 도구 | 기대 `required` |
|---|---|
| `list_containers` | (없음) |
| `get_logs` | `container` |
| `search_logs` | `container`, `pattern` |
| `compose_logs` | `project` |
| `container_exec` | `container`, `command` |
| `restart_service` | `container` |
| `container_stats` | (없음) |
| `container_inspect` | `container` |
| `container_health` | `container` |
| `log_diff` | `container`, `period1_start`, `period1_end`, `period2_start`, `period2_end` |
| `compose_up` | `project` |
| `compose_down` | `project` |
| `container_events` | (없음) |

  - `CallTool`: `container_stats` 인자 `{}`(mock `stats --no-stream --format {{json .}}` 등록) → 프로토콜 오류 없음, `IsError` false. `container_inspect` 인자 `{"container":"mycontainer"}`(mock `inspect mycontainer`, 기존 `inspectJSON` 사용) → 프로토콜 오류 없음, `IsError` false.

## 5. 문서
- README·`CLAUDE.md`: 인자별 필수/선택을 적은 곳이 없어 바꿀 줄이 없다("12 tools"는 이 이슈 밖, SRS 범위 밖 참고).
- 개발팀은 `docs/features/1-schema-required/VERIFY.md`와 `verify/1_check.sh`를 쓴다.
