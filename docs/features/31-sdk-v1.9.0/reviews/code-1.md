# 코드 검증 1회차 — #31 MCP Go SDK 올리기 (v1.8.0 → v1.9.0)

- 판정: **통과**
- 검증한 커밋: `9f5c9b0d8489da60408ec5fe4e58134d7d388c29` (`feature/31-sdk-v1.9.0`, PR #32)
- 검증한 개발 커밋: 9305a79, 123a1bf, 9f5c9b0 (설계 최종본 beea1b1 기준)
- 날짜: 2026-12-07
- 방법: 검증 워크트리 `.claude/worktrees/verify-31-code-1`(분리 HEAD)를 썼다. 바이너리는 저장소 밖 임시 폴더에 빌드했다. 끝난 뒤 워크트리와 임시 폴더를 모두 지웠다.
- 지킨 것: Docker·orbctl을 부르지 않았다. 운영 바이너리도 건드리지 않았다.

## 확인 결과
1. **바뀐 범위 (WORK_ORDER "Do not touch")**
   - `git diff --stat beea1b1 9f5c9b0`은 6개 파일이다: `go.mod`, `go.sum`, `verify/8_check.sh`, `verify/31_check.sh`(새로, 100755), #31 `VERIFY.md`(새로), #8 `VERIFY.md`.
   - `main.go`, `docker/`, `tools/`, `README.md`, `CLAUDE.md`, `docs/HANDOFF.md`, `docs/handoff/`, `docs/releases/`, #8 `reviews/`는 바뀌지 않았다. #31 SRS·HLD·LLD·QUESTIONS도 그대로다.
   - `go.mod`: require 한 줄(`v1.8.0` → `v1.9.0`)만 바뀌었다. `go 1.25.0`과 indirect 줄은 그대로다.
   - `go.sum`: go-sdk 두 줄만 바뀌었다(`h1:XVjB…`, `/go.mod h1:dL7u…`). `go mod verify`는 `all modules verified`다.
2. **전체 확인**: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`가 통과했다. `go test -count=1 ./...`도 통과했다.
3. **verify 스크립트**: 저장소 밖 폴더에서 불렀다. 7개 모두 0으로 끝났다: 31, 8, 1, 2, 3, 15, 22.
   - `31_check.sh` 출력의 `--- PASS`: `TestCallTool_HandlerErrorIsError`, `TestCallTool_MissingRequiredKeyIsError`, `TestProtocolVersions_ListTools`(하위 `2025-06-18`·`2025-11-25`·`2026-07-28`), `TestToolsList_Required`.
   - 실패 경로: 워크트리의 `go.mod`를 잠시 `v1.8.0`으로 바꾸면 `31_check.sh`가 1로 끝났다. 되돌린 뒤 `git status`가 깨끗한 것을 봤다. 커밋하지 않았다.
4. **설계와 맞는가**
   - `verify/31_check.sh`는 LLD §5.3의 본문과 글자 그대로 같다.
   - `verify/8_check.sh`는 LLD §5.2대로 바뀌었다. grep 줄을 지웠고 2행 주석을 고쳤다. 나머지는 그대로다.
   - #8 `VERIFY.md` 8행 끝에 LLD §4의 메모가 붙었다. `grep -n '#31'`은 한 줄이다.
5. **stdio 짧은 실제 확인 (LLD §5.4)**: 9f5c9b0을 임시 폴더에 빌드했다.
   - `go version -m`: go-sdk `v1.9.0 h1:XVjB…`, `vcs.revision=9f5c9b0d84…`, `vcs.modified=false`.
   - (a) `2025-06-18`과 `2025-11-25`의 결과는 둘 다 같다.
     - `protocolVersion`이 보낸 값과 같다.
     - `tools 17`이다.
     - id 3: `isError True`, `error None`, `container name or ID is required`.
     - id 4: `isError True`, `error None`, `validating "arguments": validating root: required: missing properties: ["container"]`.
   - (b) `server/discover`
     - `supportedVersions`는 `['2026-07-28', '2025-11-25', '2025-06-18', '2025-03-26', '2024-11-05']`이다.
     - `tools 17`이다.
   - 결과가 VERIFY.md 표와 LLD §5.4의 기대와 같다.
6. **문서끼리 맞는가**
   - SRS의 받아들이는 조건은 모두 채워졌다: 전체 확인, `go.mod` v1.9.0, HLD의 변화 기록(설계 검수 때 확인), stdio 17개와 `IsError` 두 가지, `31`·`8` 스크립트 0.
   - VERIFY.md의 `go.mod`/`go.sum` 요약, 스크립트 설명, "설계와 다른 곳: 없음"은 실제 차이와 맞는다.
   - #8 VERIFY.md 메모는 지금의 `8_check.sh`와 맞는다.
7. **비밀·개인정보**
   - 바뀐 줄을 `.git/info/personal-patterns`와 대조했다. 걸린 것은 0이다.
   - 바뀐 줄에 비밀 패턴(키, 토큰, 개인 키)이 없다. 홈 폴더 절대 경로(`/Users/`, `/home/`, `~/`)도 없다.
   - 커밋 메시지 본문에서 걸린 것도 0이다.

## 메모 (반려 아님)
- VERIFY.md의 stdio 확인은 123a1bf로 했다고 적혀 있다. 9f5c9b0과의 차이는 문서뿐이고, 9f5c9b0으로 다시 해도 결과가 같았다.
- 커밋 작성자 필드(이름·메일)가 personal-patterns에 걸린다. 지금까지의 모든 커밋과 같은 git 신원이라 내용이 새는 것은 아니다. 공개 저장소에 그대로 둘지는 이전 릴리스 때와 같은 기준으로 배포팀이 보면 된다.
- `go mod tidy`를 다시 돌려 차이가 없는지는 따로 보지 않았다. `go mod verify`와 빌드, 전체 확인은 통과했다.

## 질문
- 없음.
