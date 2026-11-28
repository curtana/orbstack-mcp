# LLD — #3 container_inspect가 환경 변수 값을 그대로 LLM에 보낸다

바꾸는 파일은 `tools/container_inspect.go`, `tools/container_inspect_test.go`, `README.md`, `CLAUDE.md`다. `handleContainerInspect`·`registerContainerInspect`의 시그니처와 docker 인자(`inspect <container>`)는 그대로다.

## 1. args 구조체
```go
type containerInspectArgs struct {
	Container     string `json:"container" jsonschema:"container name or ID to inspect"`
	Section       string `json:"section,omitempty" jsonschema:"section to display: env ports volumes network all (default: all)"`
	ShowEnvValues bool   `json:"show_env_values,omitempty" jsonschema:"show environment variable values in the env and all sections (default: false, values are masked as KEY=*** because they may contain secrets)"`
}
```
`jsonschema` 태그는 `WORD=`로 시작하면 안 된다(jsonschema-go 규칙). 위 문장은 `show`로 시작한다.

## 2. 가리기 함수
```go
// envMask replaces environment variable values when show_env_values is false.
const envMask = "***"

// maskEnvEntry turns "KEY=VALUE" into "KEY=***". Entries without "=" have no value and are returned unchanged.
func maskEnvEntry(entry string) string {
	key, _, found := strings.Cut(entry, "=")
	if !found {
		return entry
	}
	return key + "=" + envMask
}

// maskEnvList returns a copy of a Config.Env list with string entries masked. Other entries are kept.
func maskEnvList(env []any) []any
```
| 입력 | 출력 |
|---|---|
| `DB_PASSWORD=s3cret` | `DB_PASSWORD=***` |
| `EMPTY=` | `EMPTY=***` |
| `OPTS=a=b` | `OPTS=***` |
| `NOEQ` | `NOEQ` |

## 3. `env` 섹션
```go
func formatEnvSection(data map[string]any, showValues bool) (string, error)
```
줄을 쓸 때 `showValues`가 거짓이면 `maskEnvEntry(s)`를 쓴다. 머리 줄 `Environment Variables:`, 줄 모양 `  %s\n`, `No Config section found.`·`No environment variables configured.` 문장은 그대로다.

## 4. `all` 섹션
```go
func formatAllSection(inspectData []map[string]any, showValues bool) (string, error)
```
- `showValues`가 거짓이면 각 원소에서 `getNestedMap(elem, "Config")`로 `Config`를 얻고, `Env`가 `[]any`이면 `config["Env"] = maskEnvList(env)`. `Config`·`Env`가 없거나 모양이 다르면 그대로 둔다.
- `json.MarshalIndent(inspectData, "", "  ")`. 실패하면 `fmt.Errorf("failed to format inspect JSON: %w", err)`를 돌려준다(원래 문자열로 물러서지 않는다).
- 핸들러 호출: `case "all": return formatAllSection(inspectData, args.ShowEnvValues)`, `case "env": return formatEnvSection(data, args.ShowEnvValues)`.

## 5. 도구 설명 (`registerContainerInspect`)
`Get detailed container information. Optionally filter by section: env, ports, volumes, network, or all (default). Environment variable values are masked as KEY=*** unless show_env_values is true.`

## 6. 오류 처리
새 오류는 §4의 직렬화 실패 하나다. 나머지 분기·문장은 그대로이고, 등록 콜백이 `CallToolResult{IsError: true}`로 바꾼다(그대로).

## 7. 테스트 (`tools/container_inspect_test.go`)
픽스처 `inspectJSON`과 `mock.On("inspect mycontainer", inspectJSON, nil)`은 그대로 쓴다.
- 새 `TestMaskEnvEntry`: §2 표 네 줄.
- 고침 `TestHandleContainerInspect_EnvSection`(기본, 가림): `Environment Variables:`, `NGINX_VERSION=***`, `MY_VAR=***`, `PATH=***`가 있고 `1.25.0`·`hello`·`/usr/local/sbin`이 없다.
- 새 `TestHandleContainerInspect_EnvSectionShowValues`: `ShowEnvValues: true`이면 `NGINX_VERSION=1.25.0`, `MY_VAR=hello`가 있다(지금 단언).
- 고침 `TestHandleContainerInspect_AllSection`(가림): `abc123`, `NGINX_VERSION=***`, `"MY_VAR=***"`가 있고 `1.25.0`·`hello`·`/usr/local/sbin`이 없다. `/host/data`(다른 필드)는 그대로 있다.
- 새 `TestHandleContainerInspect_AllSectionShowValues`: `Section: "all", ShowEnvValues: true`이면 `NGINX_VERSION=1.25.0`, `MY_VAR=hello`가 있다.
- 고침 `TestHandleContainerInspect_DefaultSection`: `Section: ""`에서도 `MY_VAR=***`가 있고 `hello`가 없다.
- 새 `TestCallTool_ContainerInspectMasksByDefault`: `connectTestClient(t, mock)`(`tools/schema_test.go`의 도우미)로 `container_inspect`를 `{"container": "mycontainer", "section": "env"}`로 부른다. `IsError` 거짓, 첫 `TextContent`에 `MY_VAR=***`가 있고 `hello`가 없다.
- `tools/schema_test.go`: 바꾸지 않는다. `container_inspect`의 기대 `required`는 `container` 그대로이고, `TestCallTool_OptionalArgsOmitted`도 그대로 통과한다.
- ports·volumes·not found·empty container 테스트는 그대로 통과한다.

## 8. 문서 (같은 PR)
- `README.md` 94행: `| `container_inspect` | Get detailed container info with section filtering (env/ports/volumes/network/all). Env values are masked as `KEY=***` unless `show_env_values` is true. |`
- `CLAUDE.md` Key Design Decisions에 한 줄 더한다(Compose project discovery 줄 다음): `- **Env values masked by default**: `container_inspect` shows `Config.Env` as `KEY=***` in the env and all sections (tool output goes to the LLM); `show_env_values: true` shows values`
- 개발팀은 `docs/features/3-mask-env/VERIFY.md`와 `verify/3_check.sh`를 쓴다.
