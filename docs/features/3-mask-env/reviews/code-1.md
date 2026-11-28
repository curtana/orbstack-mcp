# 코드 검증 1회차 — #3 container_inspect 환경 변수 값 가리기

- 판정: **통과**
- 검증한 커밋: `19683da` (feature/3-mask-env)
- 날짜: 2026-11-28
- 검증 위치: 분리 워크트리 `.claude/worktrees/verify-3-1`(검증 후 삭제, `git worktree prune`), 실험은 그 밖의 임시 폴더(삭제)

## 1. 전체 확인 명령
`test -z "$(gofmt -l .)" && go vet ./... && go test ./...` → 통과(rc 0).

## 2. `verify/3_check.sh`
실행 권한 있음, rc 0. `TestMaskEnvEntry`, `TestHandleContainerInspect_*` 9개, `TestCallTool_ContainerInspectMasksByDefault`, `TestToolsList_Required`, `TestCallTool_OptionalArgsOmitted` 모두 PASS.

## 3. VERIFY.md 조건
| 조건 | 결과 |
|---|---|
| `TestMaskEnvEntry` 네 줄(LLD §2 표) | 맞음 |
| 기본 인자에서 env·all·section 생략에 값 없음, `KEY=***` 있음, all의 `/host/data`·`abc123` 그대로 | 테스트 단언 확인, 통과 |
| `show_env_values: true`이면 지금 출력 | `_EnvSectionShowValues`·`_AllSectionShowValues` 통과 |
| MCP 경유 0값에서 가림 | `TestCallTool_ContainerInspectMasksByDefault` 통과 |
| `schema_test.go` 안 바뀜, `required`는 `container`뿐 | diff 없음, 실제 `tools/list`에서도 `["container"]` |
| `all` 경로에 원문 JSON으로 물러서는 길 없음 | 코드로 확인(아래) |
| 도구 설명·인자 설명·README 94행·CLAUDE.md 줄이 LLD §1·§5·§8과 같음 | 글자 그대로 같음 |
| `docker/`, `main.go`, `go.mod`, `go.sum`, `tools/register.go`, `tools/schema_test.go` 안 바뀜, ports·volumes·network 함수 안 바뀜 | `git diff d12bf80 19683da`로 확인 |

**원문 JSON으로 물러서는 길(설계 검수 메모)**: `formatAllSection`은 이제 문자열이 아니라 핸들러가 파싱한 `[]map[string]any`를 받는다. `docker inspect` 원문 `out`은 `json.Unmarshal`에만 쓰이고, 파싱 실패 때는 `failed to parse inspect JSON: %w`(json 오류는 원문을 싣지 않는다) 오류다. 예전의 두 `return rawJSON, nil` 분기는 모두 사라졌고, `MarshalIndent` 실패는 `failed to format inspect JSON: %w` 오류로 돌아간다. 가리기는 `MarshalIndent` 앞에서 끝나므로 직렬화 결과에 가리지 않은 `Config.Env`가 실리는 길이 없다. 직렬화 실패 분기는 `map[string]any`(JSON에서 온 값)로는 일어나기 어려워 테스트가 없는 것이 맞다.

## 4. 설계와 다른 곳 (개발팀 보고 판단)
- Task 1~3의 red·green 한 커밋: 받아들인다. 테스트만 넣으면 빌드가 깨져 커밋마다 전체 확인을 지킬 수 없다. 검증팀이 임시 폴더에서 가리기를 끈 변이(`maskEnvEntry`가 값을 그대로 돌려줌)로 돌려 보니 `TestMaskEnvEntry`, `_EnvSection`, `_AllSection`, `_DefaultSection`, `TestCallTool_ContainerInspectMasksByDefault`가 실패했다. `all`만 끈 변이에서는 `_AllSection`·`_DefaultSection`이 실패했다. 테스트가 동작을 지킨다.
- Task 4 MCP 테스트가 바로 통과: 받아들인다. 가림이 Task 2·3에서 기본이 되었으므로 회귀 테스트가 맞고, 위 변이에서 실패하는 것을 확인했다.
- 실제 Docker 확인 생략: 검증팀이 아래 5에서 했다. 문제 없음.
- 그 밖에 LLD·WORK_ORDER와 다른 곳은 없다.

## 5. 테스트가 다루지 않는 입력 (실제 확인)
임시 폴더에 빌드한 바이너리, 일회용 컨테이너 `omcp-verify-3-1`(`alpine:latest`, `--pull never --rm`, `-e FOO=<시험 값> -e EMPTYV= -e NOEQ -e OPTS=a=b`, `sleep`). stdio JSON-RPC로 불렀다(입력을 sleep으로 열어 둠). 응답 줄 전체를 시험 값으로 grep했다.

| 호출 | 시험 값 | `FOO`/`EMPTYV`/`OPTS`/`PATH` | `NOEQ` |
|---|---|---|---|
| section 없음 | 없음 | 모두 `KEY=***` | 그대로 |
| `all` | 없음 | 모두 `KEY=***` | 그대로 |
| `env` | 없음 | 모두 `KEY=***` | 그대로 |
| `env`, `show_env_values: false` | 없음 | 모두 `KEY=***` | 그대로 |
| section 없음 + `show_env_values: true` | 나옴 | 값 그대로(`EMPTYV=`, `OPTS=a=b`, PATH 값) | 그대로 |
| `all` + `true` | 나옴 | 값 그대로 | 그대로 |
| `env` + `true` | 나옴 | 값 그대로 | 그대로 |

- 가린 출력에는 `a=b`, PATH 값(`/usr/local/sbin`)도 응답 어디에도 없었다. 실제 `docker inspect`에서 `-e` 값이 `Config.Env` 밖에 나오지 않는다는 설계 확인과 맞다.
- `show_env_values: "true"`(문자열): SDK 스키마 검증이 `-32602 invalid params`로 거절. 값은 실리지 않음.
- `ports`·`network`(+`show_env_values: true`): 예전 모양 그대로, 시험 값 없음.
- `tools/list`: `show_env_values`는 `{"type":"boolean", description: LLD §1 문장}`, `required: ["container"]`, 도구 설명은 LLD §5 문장.
- 컨테이너는 확인 후 지웠다(남은 `omcp-verify-3-*` 0개).

## 6. 비밀·개인정보
바뀐 줄(187줄)에 비밀 패턴(API 키·토큰·개인 키·`/Users/` 경로) 0건, `.git/info/personal-patterns` 항목 0건. 시험 값은 `s3cret` 같은 뻔한 값뿐이다.

## 메모 (반려 사유 아님)
- `tools/list`가 돌려주는 도구는 13개다. README·`CLAUDE.md`의 "12 tools"는 SRS 범위 밖대로 첫 릴리스 0단계에서 맞춘다.
- `formatAllSection`은 받은 `inspectData`를 제자리에서 고친다(`config["Env"]` 대입). 지금은 핸들러가 바로 직렬화하고 버리므로 문제 없다. 나중에 같은 `inspectData`를 다른 곳에 다시 쓰면 원래 값 대신 `***`가 나올 수 있다.
