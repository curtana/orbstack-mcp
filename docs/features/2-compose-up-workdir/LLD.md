# LLD — #2 compose_down 뒤에 compose_up이 항상 실패한다

바꾸는 파일은 `tools/compose_up_down.go`, `tools/compose_up_down_test.go`, `README.md`, `CLAUDE.md`다. 함수 시그니처(`discoverWorkDir`, `handleComposeUp`, `handleComposeDown`, `registerComposeUpDown`)와 등록 콜백은 그대로다.

## 1. args 구조체 (`tools/compose_up_down.go`)
```go
type composeUpArgs struct {
	Project    string   `json:"project" jsonschema:"Compose project name"`
	Services   []string `json:"services,omitempty" jsonschema:"specific services to start (default: all)"`
	WorkingDir string   `json:"working_dir,omitempty" jsonschema:"absolute path of the project directory containing the compose file. Use when the project has no containers (e.g. after compose_down). If set, the directory is not looked up from containers"`
}
```
`composeDownArgs`는 바꾸지 않는다.

## 2. 컨테이너 없음 오류 (`discoverWorkDir`)
```go
// errNoProjectContainers is returned (wrapped) by discoverWorkDir when the project has no containers.
var errNoProjectContainers = errors.New("no containers found")
```
`psOutput == ""`일 때:
```go
return "", fmt.Errorf("%w for project %q: cannot determine working directory", errNoProjectContainers, project)
```
그 밖의 분기(`ps` 실패, JSON 파싱 실패, `inspect` 실패, 라벨 없음)와 docker 인자는 그대로다. `import`에 `errors`를 더한다.

## 3. `handleComposeUp`
```go
if args.Project == "" {
	return "", fmt.Errorf("project is required")
}

workDir := args.WorkingDir
if workDir == "" {
	var err error
	workDir, err = discoverWorkDir(ctx, exec, args.Project)
	if err != nil {
		if errors.Is(err, errNoProjectContainers) {
			return "", fmt.Errorf("%w; pass working_dir (absolute path of the directory containing the compose file) to start it", err)
		}
		return "", err
	}
}
```
그 뒤(인자 배열, `ExecCombined`, 실패 시 `compose up failed: %w`, 성공 문장)는 그대로다.

docker 인자 배열(두 경우 같음):
```
compose --project-directory <workDir> -p <project> up -d [services…]
```
`working_dir`는 다듬지 않는다(공백 제거·경로 정리·검사 없음). `== ""`만 본다.

## 4. 오류 문장
| 경우 | 문장 |
|---|---|
| `compose_up`, `working_dir` 없음, 컨테이너 없음 | `no containers found for project "p": cannot determine working directory; pass working_dir (absolute path of the directory containing the compose file) to start it` |
| `compose_down`, 컨테이너 없음 | `no containers found for project "p": cannot determine working directory` |
| `working_dir`가 틀림 | `compose up failed: <docker compose 오류>`(그대로 돌려줌) |

모두 등록 콜백이 `CallToolResult{IsError: true}`로 바꾼다(그대로).

## 5. 도구 설명 (`registerComposeUpDown`)
- `compose_up`: `Start a Docker Compose project with docker compose up -d. The working directory is taken from working_dir if given, otherwise discovered from the project's existing containers (pass working_dir when none remain, e.g. after compose_down).`
- `compose_down`: 그대로.

## 6. 테스트 (`tools/compose_up_down_test.go`)
기존 테스트는 모두 그대로 통과해야 한다(AC-2). 더하거나 고치는 것:
- 새 `TestHandleComposeUp_WorkingDir`: `mock.On("compose --project-directory /home/user/myproject -p myproject up -d web", "Creating myproject-web-1 ... done\n", nil)`만 등록. 인자 `{Project: "myproject", WorkingDir: "/home/user/myproject", Services: ["web"]}`. 단언: error nil, 결과에 `started`와 `/home/user/myproject`, `len(mock.Calls()) == 1`이고 그 호출을 `strings.Join(..., " ")`한 값이 위 키와 같다(`ps`·`inspect` 안 부름).
- 고침 `TestHandleComposeUp_ProjectNotFound`: 지금 단언(`no containers found`)에 더해 문장에 `working_dir`가 있는지, `errors.Is(err, errNoProjectContainers)`인지 본다.
- 고침 `TestHandleComposeDown_ProjectNotFound`: 지금 단언에 더해 문장에 `working_dir`가 **없는지** 본다.
- `tools/schema_test.go`: 바꾸지 않는다. `compose_up`의 기대 `required`는 `project` 그대로다.

## 7. 문서 (같은 PR)
- `README.md` 102행: `| `compose_up` | Start a Compose project. Discovers the working directory from its containers, or takes `working_dir` when none remain (e.g. after `compose_down`). |`
- `CLAUDE.md` 58행: `- **Compose project discovery**: Tools find working directories via `com.docker.compose.project.working_dir` container label; `compose_up` also accepts an explicit `working_dir` (used instead of discovery) so a project with no containers can be started`
- `compose_down` 줄(README 103행)은 그대로다.
- 개발팀은 `docs/features/2-compose-up-workdir/VERIFY.md`와 `verify/2_check.sh`를 쓴다.
