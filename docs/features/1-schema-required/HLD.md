# HLD — #1 도구 스키마의 필수 필드가 설명과 다르다

## 구성 요소
- `tools/`만 바뀐다. args 구조체의 `json` 태그(`omitempty`)와 핸들러 첫머리의 빈 값 검사.
- `docker/`(`Executor`, `Mock`)와 `main.go`는 바뀌지 않는다.
- 스키마는 지금처럼 `mcp.AddTool`이 args 구조체에서 만든다. 손으로 쓴 `InputSchema`는 넣지 않는다.

## 데이터 흐름 (tools/call)
```
클라이언트 → SDK: 스키마 검증(키가 있는지) ─실패→ JSON-RPC -32602 (핸들러 안 감)
           → registerXxx 콜백 → handleXxx: 필수 값이 "" 인지 ─""→ error → CallToolResult{IsError:true}
           → docker.Executor (docker CLI)
```

## SDK 확인 (go-sdk v1.3.1, `$(go env GOMODCACHE)/github.com/modelcontextprotocol/go-sdk@v1.3.1/mcp/`)
- `server.go:499` `AddTool` → `server.go:284` `toolForErr`가 In 타입에서 입력 스키마를 만든다(`setSchema`, `server.go:397`).
- `server.go:319-325`: 호출마다 `applySchema`(`tool.go:69-104`, 검증은 `tool.go:94` `resolved.Validate`)로 인자를 검증하고, 실패하면 `jsonrpc2.ErrInvalidParams`로 감싼 **프로토콜 오류**를 돌려준다. 핸들러는 불리지 않는다. 주석 `TODO(#450): should this be considered a tool error?`(`server.go:323`)대로 아직 tool error(`IsError`)가 아니다.
- `tool.go:41-42` 문서: "The input value is automatically validated against its input schema. Invalid input is rejected before getting to the handler."
- JSON Schema의 `required`는 키가 있는지만 본다. 생성된 스키마에 `minLength`가 없으므로 `""`는 통과한다.
- 실측(임시 모듈에서 `tools.RegisterAll` + `mcp.NewInMemoryTransports`, 2026-11-28):
  - `get_logs {}` → 프로토콜 오류 `invalid params: validating "arguments": validating root: required: missing properties: ["container"]`
  - `container_stats {}`, `container_inspect {"container":"x"}` → 같은 프로토콜 오류(각각 `container`, `section`). 이 이슈의 증상.
  - `get_logs {"container":""}` → `IsError: true`, "container name or ID is required"(핸들러 검사)
  - `restart_service {"container":""}` → 핸들러까지 가서 `docker restart --time 10 ""`를 부른다.

## 선택한 방식
1. 선택 인자는 `json` 태그에 `omitempty`를 붙인다(`container_stats.container`, `container_inspect.section`). 기본값 처리는 핸들러에 이미 있다.
2. 빈 값은 각 `handleXxx` 첫머리에서 검사한다. `get_logs`·`search_logs`·`container_health`·`container_inspect`에 이미 있는 모양(`if args.X == "" { return "", fmt.Errorf("... is required") }`)을 그대로 쓴다. 등록 콜백이 이미 error를 `IsError: true`로 바꾸므로 콜백은 손대지 않는다.
3. 키가 아예 없을 때는 SDK의 프로토콜 오류에 맡긴다. 메시지에 빠진 이름이 나오고 docker는 불리지 않는다. 받아들이는 조건은 "빈 값"이 `IsError`라고 하므로 이것으로 충분하다고 본다(사용자 확인: QUESTIONS.md 1). → **#8(go-sdk v1.8.0)부터**: SDK가 키 없음도 `CallToolResult{IsError: true}`로 돌려준다. 텍스트는 `validating "arguments": validating root: required: missing properties: [...]`(앞머리 `invalid params: ` 없음). 자세한 것은 `docs/features/8-sdk-upgrade/`.

## 버린 방식
- 스키마에 `minLength: 1`을 넣기(손으로 쓴 `InputSchema` 또는 스키마 수정): `""`도 SDK 프로토콜 오류가 되어 받아들이는 조건(`IsError: true`)과 어긋나고, 도구마다 스키마를 따로 관리해야 한다.
- 모든 필드를 `omitempty`로 하고 핸들러에서만 검사(없음·빈 값 모두 `IsError`): 클라이언트가 스키마로 필수 인자를 알 수 없게 되어 이슈의 목적과 반대다.
- 공용 검사 함수(`requireArgs` 같은 것) 만들기: 검사 한 줄짜리가 열 곳 남짓이라 이득이 작다. 기존 핸들러 모양을 따른다.
- `discoverWorkDir`에서 `project`를 한 번만 검사: `compose_logs`는 이 함수를 쓰지 않아 어차피 따로 검사해야 하므로, 세 핸들러 모두 첫머리에서 검사해 모양을 맞춘다.

## 테스트 경계
- 빈 값: 핸들러 단위 테스트. `docker.NewMock()`에 아무것도 등록하지 않고 부른 뒤 `mock.Calls()`가 비었는지 본다.
- 스키마: `tools` 패키지 테스트에서 `mcp.NewServer` + `RegisterAll` + `mcp.NewInMemoryTransports`로 실제 `tools/list`의 `required`를 13개 도구 모두 확인하고, 선택 인자를 뺀 `tools/call` 두 개를 확인한다. `jsonschema-go`를 직접 import하지 않으므로 `go.mod`는 바뀌지 않는다.
