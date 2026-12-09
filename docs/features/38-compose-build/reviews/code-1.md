# 코드 검증 1회차 — #38 `build` 옵션

- 판정: **통과**
- 검증한 커밋: `95cbcb2` (개발 9012caa · ac124e2 · 7184225 · 95cbcb2, 설계 기준 77f5c77)
- 날짜: 2026-12-09
- 방법: 분리 워크트리 `.claude/worktrees/verify-38-code-1`(검증 뒤 삭제), 바이너리는 워크트리 밖 임시 폴더에 빌드

## 확인 결과
| 항목 | 결과 |
|---|---|
| 전체 확인 `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...` | 통과 |
| `verify/38_check.sh` (실행 권한 있음) | 0으로 끝남 |
| AC-1 `compose_up` build:true → `up -d --build [svc...]` | 코드·테스트(`_Build`, `_BuildWithServices`) 일치, `--build`는 서비스 이름 앞 |
| AC-2 `compose_service` up+build → `up -d --no-deps --build <svc>` | 일치(`_UpBuild`) |
| AC-3 stop/restart + build:true → 인자 그대로, 오류 없음 | 일치(`_BuildIgnoredForStopRestart`). `stop`·`restart` 분기 코드 변경 없음 |
| FR-3 build false/생략 → 기존 인자 그대로 | `if args.Build`일 때만 붙음. 기존 `*_test.go`에서 지운 줄 0, 기존 mock 키 그대로 통과 |
| FR-5 빌드 실패 → `compose up failed: …` | 기존 오류 경로 그대로(`_BuildFails`) |
| AC-4 `TestToolsList_Required` 표 변경 없음 | 통과. `tools/list`에서 `build`는 `boolean`, required 아님(compose_up `[project]`, compose_service `[project, service, action]`), 도구 17개 |
| AC-5 README·CLAUDE.md | LLD §6 문구와 일치. Description은 LLD §5와 일치 |
| 손대지 말 파일(`docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`) | 변경 없음 |
| 바뀐 줄의 비밀·개인정보 | 비밀 패턴·개인 표지 0건 |

## 실제 Docker 확인 (짧게)
- 임시 폴더에 Compose 프로젝트 `omcp-verify-38-r1`(서비스 `app`, `build: .`, `image: omcp-verify-38-app:local`, Dockerfile `FROM alpine:3.20` + `CMD ["sleep","300"]`). `alpine:3.20`은 로컬에 있었고 빌드 로그상 pull 없음(`load metadata … 0.0s`).
- 새로 빌드한 바이너리를 stdio로 띄워 호출했다.
  - `compose_up` `{working_dir, build: true}` → `isError` 없음, 머리말 `Compose project "omcp-verify-38-r1" started …` 뒤에 빌드 출력과 `Container … Started`. 컨테이너 Up.
  - Dockerfile CMD를 `sleep 301`로 바꾼 뒤 `compose_service` `{action: up, build: true}` → 이미지 다시 빌드, `Container … Recreate`·`Started`, 새 컨테이너의 Cmd가 `["sleep","301"]`.
  - `compose_service` `{action: stop, build: true}` → 빌드 없이 `stop done`만.
- 정리: `docker compose … down`, `omcp-verify-38-app:local` 이미지 삭제, 임시 폴더 삭제. 남은 `omcp-verify-38*` 컨테이너·네트워크·이미지·dangling 이미지 0. 사용자 Compose 프로젝트 3개와 `alpine:3.20`은 그대로. `docker compose config`는 쓰지 않았다.

## 설계와 다른 곳
- jsonschema 기본값 표기를 `Default: false` → `(default: false)`로 바꾸고 LLD §1도 같이 고쳤다(VERIFY.md에 적힘, PM 지시). 문서와 코드가 맞으므로 문제 없음.

## 메모 (반려 아님)
- 빌드 출력에는 BuildKit의 `exporting manifest sha256:…` 같은 줄까지 모두 담겨 결과가 길다. QUESTIONS Q1 결정(거르지 않음)대로다.
