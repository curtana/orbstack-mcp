# 코드 검증 1회차 — #1 도구 스키마의 필수 필드가 설명과 다르다

- 판정: **통과**
- 검증한 커밋: `c64be639987be6a4fc1324b43bcbf71cf63d5324` (c64be63, feature/1-schema-required)
- 날짜: 2026-11-28
- 검증 장소: 분리 워크트리 `.claude/worktrees/verify-1-1`(검증 후 삭제·`git worktree prune`), 실험은 그 밖의 임시 폴더(삭제함). 실제 Docker는 쓰지 않았다(가짜 `docker` 스크립트를 PATH 앞에 둠).

## 1. 전체 확인 명령
`test -z "$(gofmt -l .)" && go vet ./... && go test ./...` → 종료 0. `tools` 패키지 ok.

## 2. `verify/1_check.sh`
워크트리 안과 다른 디렉터리(`/tmp`)에서 각각 실행 → 둘 다 종료 0. 대상 테스트 8개(log_diff 하위 5개 포함) 모두 PASS.

## 3. VERIFY.md 조건
| 조건 | 결과 |
|---|---|
| `TestToolsList_Required`: 13개, `required`가 LLD §4 표와 같음 | 확인. 실제 바이너리 `tools/list`도 13개, 표와 일치(`container_stats` 없음, `container_inspect` `["container"]`) |
| `TestCallTool_OptionalArgsOmitted` | 확인. 실제 바이너리에서도 `container_stats {}` → `IsError: false`, `container_inspect {"container":"x"}` → `IsError: false` |
| `TestHandle*_Empty*`: LLD §2 문장, docker 호출 없음 | 확인. 각 핸들러 맨 앞, LLD 순서대로 검사. 실제 바이너리에서 빈 값 10가지 모두 `isError: true`와 해당 문장, 가짜 docker 호출 기록 없음 |
| 키 없음은 SDK `-32602` 그대로 (QUESTIONS 1 (가)) | 확인. `container_inspect {}`, `restart_service {}`, `log_diff`(period2_end 없음), `compose_up {}` → `-32602 ... missing properties: [...]` |
| `docker/`, `main.go`, `go.mod`, 이름·설명·출력 형식 불변 | 확인. `git diff ad978ac c64be63`에 `docker/`·`main.go`·`go.mod`·`go.sum` 변경 없음. 바뀐 태그는 두 json 태그의 `omitempty`뿐, `jsonschema` 설명 그대로 |

## 4. 설계(LLD · WORK_ORDER)와 다른 곳
- Task 1·2를 한 커밋(e7b10b2)으로 묶음 → **문제 없음.** 커밋마다 전체 확인을 통과시키려는 이유가 타당하다. red 여부는 직접 재현했다: c64be63에서 두 `omitempty`만 되돌리면 `TestToolsList_Required`(`container_inspect: required = [container section]`, `container_stats: required = [container]`)와 `TestCallTool_OptionalArgsOmitted`(`missing properties: ["container"]`/`["section"]`)가 이슈의 이유로 실패한다.
- 공통 단언 `assertRequiredError`(restart_service_test.go) → **문제 없음.** LLD §4의 세 단언(error non-nil, 문장 포함, `len(mock.Calls()) == 0`)을 그대로 한다. 테스트 코드만이고 동작 차이 없음.
- 그 밖의 차이 없음. 테스트 이름·인자·문장이 WORK_ORDER Task 3과 같다.

## 5. 테스트가 다루지 않는 입력 (실제 바이너리, stdio JSON-RPC)
| 입력 | 결과 | 판단 |
|---|---|---|
| `container_stats {"container":""}` | `IsError: false`, `docker stats --no-stream --format {{json .}}`(전체) | 설명대로 |
| `restart_service {"container":"   "}` | 핸들러 검사 통과, `docker restart --time 10 "   "` 호출 → docker 오류를 그대로 돌려줌 | SRS 범위 밖(공백 값). 다른 컨테이너를 바꾸지 않음 |
| `restart_service {"container":null}` | `-32602 ... type ... has type "null", want "string"` | SDK가 거절, docker 호출 없음 |
| `container_exec {"container":"","command":""}` | `container name or ID is required`(첫 것 하나) | LLD 순서대로 |

## 6. 비밀 · 개인정보
바뀐 줄(`git diff ad978ac c64be63`의 추가 줄)에서 키·토큰·비밀번호·개인 키·홈 경로·메일 패턴, `.git/info/personal-patterns` 8개 모두 0건. 커밋 메시지에도 없음.

## 반려
없음.

## 메모
- 공백만 있는 값은 docker로 그대로 넘어가 docker 오류가 난다. SRS 범위 밖이고 요구하지 않는다.
- `assertRequiredError`가 `restart_service_test.go`에 있어 다른 테스트 파일에서 찾기 어렵다. 쓸 일이 늘면 공통 테스트 파일로 옮기는 것도 방법이다.
- `restart_service` 설명과 실제 동작(컨테이너 하나)이 다른 점은 SRS 범위 밖 메모 그대로 남아 있다.
