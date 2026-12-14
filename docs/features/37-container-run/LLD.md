# LLD — #37 `container_run`

## 바꿀 파일
| 파일 | 바꾸는 것 |
|---|---|
| `docker/executor.go` | `Result` 타입, `Executor.ExecResult` |
| `docker/cli.go` | `(*CLI).ExecResult` |
| `docker/mock.go` | `runResults` 맵, `OnResult`, `ExecResult` |
| `docker/cli_test.go` | `ExecResult` 테스트 |
| `tools/container_run.go` (새) | args, 핸들러, 등록, 마운트 검사, 출력 자르기 |
| `tools/container_run_test.go` (새) | 핸들러 테스트 |
| `tools/register.go` | `registerContainerRun(server, exec)` (맨 끝) |
| `tools/schema_test.go` | 필수 표에 `container_run`, CallTool 테스트, `TestProtocolVersions_ListTools`의 도구 수 `17` → `18` |
| `README.md`, `CLAUDE.md` | §7 |

`main.go`, 다른 도구 파일은 바꾸지 않는다.

## 1. args 구조체 (`tools/container_run.go`)
```go
type runMount struct {
	Host      string `json:"host" jsonschema:"absolute host path to bind-mount. Must be under a root listed in the server's ORBSTACK_MCP_MOUNT_ROOTS environment variable"`
	Container string `json:"container" jsonschema:"absolute path inside the container"`
	ReadOnly  bool   `json:"ro,omitempty" jsonschema:"mount read-only (default: false)"`
}

type containerRunArgs struct {
	Image      string            `json:"image" jsonschema:"image to run, e.g. alpine:3.20"`
	Command    []string          `json:"command,omitempty" jsonschema:"command and arguments after the image, passed as is without a shell (default: the image's command)"`
	Detach     bool              `json:"detach,omitempty" jsonschema:"start in the background and return its name; use container_exec, then container_stop (it is removed when it stops). Give a long-running command, e.g. sleep 3600 (default: false)"`
	User       string            `json:"user,omitempty" jsonschema:"user to run as, e.g. 10001 (default: the image's user)"`
	ReadOnly   bool              `json:"read_only,omitempty" jsonschema:"mount the container's root filesystem read-only (default: false)"`
	Mounts     []runMount        `json:"mounts,omitempty" jsonschema:"host folders or files to bind-mount"`
	Env        map[string]string `json:"env,omitempty" jsonschema:"environment variables as name to value. Do not put secrets here; values are not echoed by this tool"`
	Network    string            `json:"network,omitempty" jsonschema:"none or bridge (default: none)"`
	Pull       string            `json:"pull,omitempty" jsonschema:"image pull policy: missing, never or always (default: missing)"`
	NamePrefix string            `json:"name_prefix,omitempty" jsonschema:"container name prefix; a random 8-hex-digit suffix is added (default: omcp-run)"`
	Timeout    int               `json:"timeout,omitempty" jsonschema:"seconds to wait for the container to finish before killing it; not used with detach (default: 60)"`
}
```
필수는 `image`(구조체)와 `mounts[].host`·`mounts[].container`(항목)뿐이다.

상수와 이름 접미사:
```go
const (
	runDefaultTimeout = 60
	runOutputLimit    = 16384
	runDefaultPrefix  = "omcp-run"
	mountRootsEnv     = "ORBSTACK_MCP_MOUNT_ROOTS"
)

// runSuffix returns 8 random lowercase hex digits (crypto/rand). Tests replace it.
var runSuffix = func() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}
```

## 2. docker 층
`docker/executor.go`:
```go
// Result is what ExecResult returns.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// (Executor에 추가)
// ExecResult runs "<binary> <args>" and returns stdout, stderr and the exit code.
// A non-zero exit is not an error. err is set (ExitCode -1) only when the binary
// could not be run or ctx ended first; output read so far is still returned.
ExecResult(ctx context.Context, args ...string) (Result, error)
```
`docker/cli.go`:
```go
func (c *CLI) ExecResult(ctx context.Context, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, c.name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	if err == nil {
		return res, nil
	}
	res.ExitCode = -1
	if ctxErr := ctx.Err(); ctxErr != nil {
		return res, fmt.Errorf("%s %s: %w", c.name, args[0], ctxErr)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, fmt.Errorf("%s %s: %w", c.name, args[0], err)
}
```
오류 문장에는 `args[0]`(`run`)만 들어가고 나머지 인자(env 값)는 들어가지 않는다.

`docker/mock.go`:
```go
type Mock struct {
	calls      [][]string
	results    map[string]mockResult
	runResults map[string]mockRunResult // NewMock에서 만든다
}
type mockRunResult struct {
	res Result
	err error
}
// OnResult registers a response for ExecResult. The key is the joined args.
func (m *Mock) OnResult(args string, res Result, err error)
// ExecResult records the call like Exec; an unregistered key returns
// Result{ExitCode: -1} and "unexpected docker command: docker <key>".
func (m *Mock) ExecResult(ctx context.Context, args ...string) (Result, error)
```
`On`으로 등록한 키는 `ExecResult`가 찾지 않고, `OnResult` 키는 `Exec`·`ExecCombined`가 찾지 않는다.

## 3. 핸들러
```go
func handleContainerRun(ctx context.Context, exec docker.Executor, args containerRunArgs) (string, error)
func checkMount(m runMount, roots []string) (string, error) // --mount 값을 돌려준다
func mountRoots() []string                                 // 실제 경로로 바꾼 허용 루트
func truncateOutput(s string) string
func formatStreams(r docker.Result) string
func registerContainerRun(server *mcp.Server, exec docker.Executor)
```
검사 순서(첫 실패에서 멈추고 docker를 부르지 않음):
1. `image == ""` → `image is required`. `strings.HasPrefix(image, "-")` → `image %q must not start with "-"`.
2. `network`: 비면 `none`. `none`·`bridge`가 아니면 → `network must be "none" or "bridge", got %q`.
3. `pull`: 비면 `missing`. 검사하지 않는다(docker가 거절).
4. env: 이름을 `sort.Strings`로 정렬. 이름이 비었거나 `=`를 담으면 → `env name %q is invalid`(값은 싣지 않음).
5. mounts가 있으면 `roots := mountRoots()`. 비면 → `mounts are refused: ORBSTACK_MCP_MOUNT_ROOTS is not set`. 항목마다 `checkMount`.
6. `name := prefix + "-" + runSuffix()` (`name_prefix`가 비면 `omcp-run`).

`mountRoots()`: `filepath.SplitList(os.Getenv(mountRootsEnv))`의 항목마다, 절대 경로가 아니면 건너뛰고, `filepath.EvalSymlinks`가 실패하면 건너뛰고, 성공한 실제 경로를 모은다.

`checkMount(m, roots)` (검사 순서대로):
1. `m.Host == "" || m.Container == ""` → `mount host and container paths are required`
2. `strings.ContainsAny(m.Host, ",\r\n") || strings.ContainsAny(m.Container, ",\r\n")` → `mount paths must not contain "," or line breaks`
3. `!filepath.IsAbs(m.Host)` → `mount host path %q must be absolute`
4. `clean := filepath.Clean(m.Host)`; `blockedPath(clean)` → `mount host path %q is not allowed (.secrets, run/secrets or docker.sock)`
5. `real, err := filepath.EvalSymlinks(clean)`; 실패 → `mount host path %q: %w`
6. `blockedPath(real)` → 4와 같은 오류. `strings.ContainsAny(real, ",\r\n")` → 2와 같은 오류(심볼릭 링크가 가리키는 실제 경로에 든 경우).
7. 어떤 루트 `r`에 대해 `real == r || strings.HasPrefix(real, r+string(filepath.Separator))`가 아니면 → `mount host path %q is outside ORBSTACK_MCP_MOUNT_ROOTS`
8. 돌려줌: `"type=bind,source=" + real + ",target=" + m.Container`, `m.ReadOnly`면 `+ ",readonly"`.

`foldPath(p string) string`: 각 rune을 `unicode.SimpleFold` 순환(orbit)에서 가장 작은 rune으로 바꾼다(유니코드 단순 대소문자 접기, `strings.EqualFold`와 같은 기준).

```go
func foldPath(p string) string {
	var b strings.Builder
	for _, r := range p {
		m := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < m {
				m = f
			}
		}
		b.WriteRune(m)
	}
	return b.String()
}
```

`blockedPath(p)`: `fp := foldPath(p)`; `strings.Contains(fp, foldPath(".secrets")) || strings.Contains(fp, foldPath("run/secrets")) || strings.Contains(fp, foldPath("docker.sock"))`. (검사 단어도 같은 함수로 접는다. 결과는 `.SECRETS`, `RUN/SECRETS`, `DOCKER.SOCK`이다.)
- 대소문자를 무시하는 까닭: macOS 기본 APFS는 유니코드 대소문자 접기로 이름을 비교해 `root/.SECRETS`, `root/.ſecrets`가 실제 `.secrets` 폴더를 가리키는데, `filepath.EvalSymlinks`는 적힌 글자를 실제 이름으로 고치지 않는다. 그래서 4단계와 6단계 모두 접은 경로로 검사한다.
- 접기 근거(Go `unicode.SimpleFold` 순환, Unicode CaseFolding.txt의 C·S 항목):
  - `S`(U+0053) → `s`(U+0073) → `ſ`(U+017F, LONG S) → `S`. 가장 작은 rune은 `S`라서 `ſ`, `s`, `S`가 모두 `S`가 된다. 그래서 `.ſecrets`, `run/ſecrets`, `docker.ſock`이 막힌다.
  - `K`(U+004B) → `k`(U+006B) → `K`(U+212A, KELVIN SIGN) → `K`. 셋 다 `K`가 되어 `docker.socK`가 막힌다.
  - `.`, `/`는 순환이 없어 그대로다.
- `foldPath`를 고른 까닭: 접기의 정의(단순 접기 순환)를 그대로 써서 글자마다 따로 따질 필요가 없다. 검증팀 예시 `strings.ToLower(strings.ToUpper(p))`도 `ſ`·`K`에는 같은 결과를 내지만, 대소문자 변환(mapping)을 두 번 거친 것이지 접기 자체가 아니라서 다른 글자에서 같다는 보장을 따로 확인해야 한다. `strings.EqualFold`는 같은 기준이지만 경로 안의 부분 문자열 검사(`Contains`)에 바로 쓸 수 없어 접은 문자열을 만든다.
- 완전 접기(ß→ss, 합자 ﬀ·ﬁ·ﬂ·ﬃ·ﬄ·ﬅ·ﬆ→ff·fi·fl·ffi·ffl·st)는 필요 없다. 여러 글자로 펼쳐지는 접기 중 ASCII가 되는 것은 `ss`, `ff`, `fi`, `fl`, `ffi`, `ffl`, `st`뿐인데, `.secrets`·`run/secrets`·`docker.sock`에는 이 글자 조합이 없어 그런 글자가 든 이름은 막을 이름과 같아질 수 없다.
- 쉼표와 줄바꿈(`\r`, `\n`)을 거절하는 까닭: `--mount` 값은 CSV로 읽혀 쉼표 뒤가 새 키가 되고(키를 덧붙이거나 덮어씀), 줄바꿈이 있으면 첫 줄만 쓰여 뒤의 `,readonly`가 조용히 빠진다.

7단계 허용 루트 비교는 대소문자를 가린다(그대로 둔다). 적힌 대소문자가 루트와 다르면 루트 밖으로 보고 거절한다. 거절 쪽이라 비밀이 새지 않고, 대소문자를 무시하게 바꾸면 대소문자를 가리는 볼륨에서 다른 폴더를 루트 안으로 잘못 볼 수 있다. 클라이언트는 루트와 같은 대소문자로 적으면 된다.
오류 문장의 `%q`는 클라이언트가 준 `m.Host`다. 허용 루트 목록은 싣지 않는다.

## 4. docker 인자
```
run [-d] --rm --name <name> --pull <pull> --network <network>
    [--read-only] [--user <user>] [-e <이름>=<값> ...(이름순)] [--mount <spec> ...(받은 순서)]
    <image> [command ...]
```
- `-d`는 `detach`일 때만, `run` 바로 뒤.
- 예(Mock 키, 접미사 `abcd1234`):
  - 기본: `run --rm --name omcp-run-abcd1234 --pull missing --network none alpine:3.20`
  - 띄워 두기: `run -d --rm --name omcp-run-abcd1234 --pull missing --network none alpine:3.20 sleep 3600`
  - 전부: `run --rm --name omcp-verify-37-x-abcd1234 --pull never --network bridge --read-only --user 10001 -e A=1 -e B=2 --mount type=bind,source=<real>,target=/data,readonly alpine:3.20 cat /data/a.txt`
- 시간 초과 정리: `kill <name>` (`Exec`, `context.WithoutCancel(ctx)`).

## 5. 실행과 출력
기다리기(`detach == false`):
```go
timeout := args.Timeout
if timeout <= 0 {
	timeout = runDefaultTimeout
}
runCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
defer cancel()
res, err := exec.ExecResult(runCtx, dockerArgs...)
```
- `err`가 `context.DeadlineExceeded`나 `context.Canceled`를 감쌈(`errors.Is`):
  - `exec.Exec(context.WithoutCancel(ctx), "kill", name)`.
  - 오류: `run <reason>; <killNote>\n<formatStreams(res)>`
    - reason: `timed out after <timeout> seconds` / `was canceled`
    - killNote: 성공 `killed container <name> (removed by --rm)`, 실패 `docker kill <name> failed: <kill 오류>`
- 그 밖의 `err` → `run failed: %w`.
- `res.ExitCode == 125` → 오류 `run failed (docker exit code 125): <truncateOutput(res.Stderr)>`.
- 그 밖(0 포함) → 결과 `Container <name> exited with code <code>\n<formatStreams(res)>`.

`formatStreams(r)`:
```
--- stdout ---
<stdout 또는 (empty)>
--- stderr ---
<stderr 또는 (empty)>
```
스트림마다: 빈 문자열이면 `(empty)\n`, 아니면 `truncateOutput` 뒤 `\n`으로 끝나지 않으면 `\n`을 붙인다.

`truncateOutput(s)`: `len(s) <= 16384`면 그대로. 아니면 `cut := 16384`에서 `!utf8.RuneStart(s[cut])`인 동안 `cut--`, `s[:cut] + fmt.Sprintf("\n... [truncated: showed %d of %d bytes]\n", cut, len(s))`.

띄워 두기(`detach == true`, `timeout`은 읽지 않음):
- `out, err := exec.Exec(ctx, dockerArgs...)`; 오류 → `run failed: %w`.
- 결과: `Started container <name> (ID <strings.TrimSpace(out)>) in the background with --rm.\nUse container_exec with container <name>, then container_stop; it is removed when it stops.`

## 6. 도구 설명 (Description)
`Run a throwaway test container with docker run --rm. By default waits for it to finish (up to timeout seconds, then the container is killed) and returns the exit code, stdout and stderr (each cut to 16384 bytes). With detach: true it starts in the background; then use container_exec and container_stop, and it is removed when it stops. network is none unless set to bridge. Host paths in mounts must be under a root listed in the server's ORBSTACK_MCP_MOUNT_ROOTS environment variable (absolute, symlinks resolved); paths containing .secrets, run/secrets or docker.sock (any letter case), a comma or a line break are refused. Env values are not echoed by this tool.`

register는 다른 도구와 같다(`return nil, nil, err` / `TextContent`).

## 7. 문서
README:
- `Features`: `**17 tools**` → `**18 tools**`.
- `Control` 표 끝에 한 줄: `` | `container_run` | Run a throwaway test container (`docker run --rm`). Waits and returns exit code, stdout, stderr (each cut to 16384 bytes; killed after `timeout`), or with `detach: true` starts it for `container_exec` and `container_stop`. Network `none` by default. Mounts only under `ORBSTACK_MCP_MOUNT_ROOTS` (see Configuration). | ``
- Arguments 표(`compose_service` 다음 줄): `` | `container_run` | `image` | `command` (image's), `detach` (false), `user`, `read_only` (false), `mounts` (`[{host, container, ro}]`), `env` (`{name: value}`), `network` (`none`; or `bridge`), `pull` (`missing`), `name_prefix` (`omcp-run`), `timeout` (60 seconds, not with `detach`) | ``
- `Configuration` 끝(Cursor 다음)에 절을 더한다:

````markdown
### Mount roots for `container_run`

`container_run` bind-mounts host paths only under the folders listed in the server's `ORBSTACK_MCP_MOUNT_ROOTS` environment variable: absolute paths separated by `:` (`~` is not expanded; symlinks are resolved). If it is unset or empty, every request with `mounts` is refused. Use dedicated test folders, not your home or workspace root: anything under a root, including secret files or sockets inside it, can be mounted. Paths containing `.secrets`, `run/secrets` or `docker.sock` (in any letter case), a comma or a line break are always refused.

Claude Code (if the server is already added, remove it first with `claude mcp remove --scope user orbstack`, or add the `env` key below to its entry in `~/.claude.json`):

```bash
claude mcp add --scope user orbstack -e ORBSTACK_MCP_MOUNT_ROOTS=/Users/you/mcp-mount-test -- ~/.local/bin/orbstack-mcp
```

Claude Desktop (`claude_desktop_config.json`):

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

Reconnect the server after changing it (Claude Code: `/mcp`; Claude Desktop: restart the app).
````

`CLAUDE.md`:
- `exposes 17 tools` → `exposes 18 tools`, `17 tool handlers` → `18 tool handlers`.
- `docker/` 문단: `` `Exec` (stdout) and `ExecCombined` (stdout+stderr) methods `` → `` `Exec` (stdout), `ExecCombined` (stdout+stderr) and `ExecResult` (stdout, stderr and exit code separately; a non-zero exit is not an error) methods ``, 그리고 Mock 문장 뒤에 `` `ExecResult` responses are registered with `mock.OnResult("args", docker.Result{…}, err)`. ``
- Key Design Decisions 끝에 한 줄: `` - **`container_run` is a throwaway test runner**: always `docker run --rm` with a generated name `<name_prefix>-<8 hex>`; network `none` unless `bridge`; no privileged/cap/port/host-network args; bind mounts only under `ORBSTACK_MCP_MOUNT_ROOTS` (real paths via `filepath.EvalSymlinks`; `.secrets`, `run/secrets`, `docker.sock` refused in any letter case; `,` and line breaks refused); wait mode returns exit code + stdout/stderr cut to 16384 bytes each and kills the container by name on timeout (default 60s); exit code 125 (docker failed) is an error; `detach` hands off to `container_exec`/`container_stop` ``

## 8. 오류 처리 요약
| 경우 | 결과 |
|---|---|
| 인자·마운트 검사 실패 | 오류, docker 안 부름 |
| 기다리기, 종료 코드 0~124·126 이상·-1(신호) | 결과(IsError 아님) |
| 기다리기, 종료 코드 125 | 오류 + stderr |
| 기다리기, 시간 초과·취소 | `kill <name>` 뒤 오류 + 부분 출력 |
| docker 실행 불가 | `run failed: …` |
| 띄워 두기 실패 | `run failed: docker run: exit status N: <stderr>` |

## 바뀐 것
- 2026-12-14, 설계 검수 1회차 반려(`reviews/design-1.md`) 반영:
  - R1: `blockedPath`가 소문자로 바꾼 경로를 검사한다(§3). WO Task 3에 `.SECRETS`·`Run/Secrets`·`Docker.Sock` 거절 시험을 더했다. SRS FR-8·AC-5, HLD, 도구 설명(§6), README·CLAUDE.md 문장(§7)에 "대소문자 무시"를 적었다.
  - M1: `TestProtocolVersions_ListTools`의 도구 수 17 → 18을 바꿀 파일 표와 WO Task 5에 넣었다.
  - M2: `host`·`container`(와 실제 경로)의 `\r`·`\n`을 쉼표처럼 거절한다(§3 2·6단계, 오류 `mount paths must not contain "," or line breaks`). WO Task 3에 시험을 더했다.
  - M3: 허용 루트 비교는 대소문자를 가리는 채로 둔다(§3 끝에 근거).
  - M6: 2단계가 `host`의 쉼표도 보게 하여 SRS FR-8 문구("`host`·`container`")와 맞췄다.
- 2026-12-14, 설계 검수 2회차 반려(`reviews/design-2.md`) 반영:
  - R1': `blockedPath`가 `strings.ToLower` 대신 `foldPath`(유니코드 단순 대소문자 접기, `unicode.SimpleFold` 순환의 가장 작은 rune)로 접은 경로를 검사한다(§3). `ſ`(U+017F)·`K`(U+212A) 근거와 완전 접기가 필요 없는 까닭을 §3에 적었다. HLD 이름 검사 문장에 같은 기준을 덧붙였다. WO Task 3에 `root/.ſecrets`·`root/run/ſecrets`·`root/docker.ſock`·`root/docker.soc` + U+212A 거절 시험을 더했다. 다른 검사·인자·문구는 바꾸지 않았다.
