# VERIFY — #8 MCP Go SDK v1.3.1 → v1.8.0

## 실행
```sh
verify/8_check.sh          # 어디서 불러도 된다. 통과하면 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```
`verify/8_check.sh`는 `go.mod`의 `require github.com/modelcontextprotocol/go-sdk v1.8.0` 줄을 확인하고, 새 테스트 2개와 기존 SDK 경유 테스트 4개를 `-v`로 돌린다. → #31부터 이 줄 확인은 빠졌다. 판 확인은 verify/31_check.sh가 한다.

## 살펴볼 조건
- **`--- PASS` 줄**: `go test -run`은 맞는 테스트가 하나도 없어도 `ok`로 끝난다. 그래서 출력에 아래 9줄이 `--- PASS`로 찍혀야 한다. 새 테스트 5줄(아래 굵은 것)은 스크립트도 확인하고, 없으면 `missing PASS: <이름>`을 찍고 1로 끝난다(이름 하나를 틀리게 바꾼 복사본으로 1이 나는 것을 한 번 확인).
  - **`TestCallTool_MissingRequiredKeyIsError`**, **`TestProtocolVersions_ListTools`**와 그 하위 **`/2025-06-18`**·**`/2025-11-25`**·**`/2026-07-28`**
  - `TestToolsList_Required`, `TestCallTool_OptionalArgsOmitted`, `TestCallTool_OrbstackStatus`, `TestCallTool_ContainerInspectMasksByDefault`
- `TestCallTool_MissingRequiredKeyIsError`: 경우마다 `CallTool`의 `err == nil`, `IsError == true`, 텍스트 조건. docker Mock 호출 0번.
  - `get_logs {}`이면 `missing properties: ["container"]`
  - `compose_service {"project":"p","service":"s"}`이면 `missing properties: ["action"]`
  - `container_inspect {"container":"x","show_env_values":"true"}`(인자 타입 틀림, FR-5)이면 `validating "arguments"`
- `TestProtocolVersions_ListTools`: 버전 3개 모두 `InitializeResult().ProtocolVersion`이 요청한 값과 같고, 도구는 17개다.
- `go.mod`의 indirect 버전은 LLD §1과 같다(`go mod tidy` 결과 그대로). `go 1.25.0`도 그대로다.
- `main.go`, `docker/`, 도구 파일, 기존 테스트 함수, README는 바뀌지 않았다. 바뀐 것은 테스트 헬퍼 `connectTestClientWithOrb`뿐이다. 이 헬퍼는 이제 `connectTestClientVersion(…, "")`을 부른다.
- 문서: `CLAUDE.md` "Key Design Decisions"에 "Input validation errors are tool results" 한 줄을 넣었다. LLD §5의 바깥 백틱은 빼고 안쪽 문장만 옮겼다. `docs/features/1-schema-required/VERIFY.md` 13번째 줄 끝에는 #8 메모를 붙였다.

## Red / Green
- `TestProtocolVersions_ListTools`는 v1.3.1에서 컴파일되지 않는다. `ClientSessionOptions`에 `ProtocolVersion` 필드가 없어서다. 그래서 테스트와 SDK 변경을 한 커밋(Task 1)에 넣었다. #1·#15와 같은 방식이다.
- `TestCallTool_MissingRequiredKeyIsError`는 v1.3.1에서 한 번 돌려 보았다. 컴파일만 되게 헬퍼 인자를 잠시 `nil`로 바꾸고 돌린 뒤 되돌렸다. 세 경우 모두 `invalid params: validating "arguments": …` 프로토콜 오류로 실패했다.

## 짧은 실제 확인 (LLD §6.3)
2026-12-01에 기능 브랜치를 임시 폴더에 `go build`해 바이너리를 만들었다. 운영 바이너리는 그대로 두었다. 읽기 도구만 불렀고, 끝난 뒤 바이너리와 폴더는 지웠다.
- (a) `initialize` `2025-06-18` / `2025-11-25`
  - `protocolVersion`은 보낸 값과 같았다.
  - `tools 17`.
  - id 3 `list_containers`와 id 4 `orbstack_status`는 `isError False`이고 `error` 없음.
  - id 5 `get_logs {}`는 `isError True`이고 텍스트는 `validating "arguments": validating root: required: missing properties: ["container"]`.
  - 두 버전 결과가 같았다.
- (b) `server/discover`(`_meta` `2026-07-28`)
  - `supportedVersions`는 `2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05`.
  - `tools 17`.
  - `orbstack_status`는 `isError False`이고 `error` 없음.

## 이 브랜치 밖
릴리스 뒤 Claude Code(`/mcp`)와 Claude 데스크톱(앱 재시작)에서 다시 연결해 확인하는 일은 PM이 맡는다(LLD §6.4).

## 설계와 다른 곳
- PM 결정에 따라 `TestCallTool_MissingRequiredKeyIsError` 표에 `container_inspect` 타입 틀림 경우를 한 줄 더했다.
- 같은 결정에 따라 `verify/8_check.sh`에 `--- PASS` 줄 확인을 더했다. LLD §6.2 스크립트에 덧붙인 것이다.
- 그 밖에 설계와 다르게 한 곳은 없다.
