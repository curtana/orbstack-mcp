# 코드 검증 1회차 — #8 MCP Go SDK 올리기 (v1.3.1 → v1.8.0)

- 판정: **통과**
- 검증한 커밋: `7ef9e0e952e9af5629fafede1c8ba229b6d93778` (`feature/8-sdk-upgrade`)
- 검증한 개발 커밋: 7d82df4, 83ae98c, 7ef9e0e
- 날짜: 2026-12-01
- 방법: 검증 워크트리 `.claude/worktrees/verify-8-1`(분리 HEAD)를 썼다. 입력 시험과 red 확인은 `git archive`로 임시 폴더에 푼 복사본에서 했다. 끝난 뒤 워크트리와 임시 폴더를 모두 지웠다.
- 지킨 것: docker·orbctl의 상태를 바꾸는 명령을 쓰지 않았다. 운영 바이너리도 건드리지 않았다.

## 확인 결과
1. **전체 확인**: `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...`가 통과했다.
2. **`verify/8_check.sh`**: 저장소 밖 디렉터리에서 불러도 0으로 끝났다. 출력의 `--- PASS` 줄은 VERIFY.md가 말한 9줄과 같다.
   - 새 테스트: `TestCallTool_MissingRequiredKeyIsError`, `TestProtocolVersions_ListTools`, 그 하위 `/2025-06-18`·`/2025-11-25`·`/2026-07-28`
   - 기존 테스트: `TestToolsList_Required`, `TestCallTool_OptionalArgsOmitted`, `TestCallTool_OrbstackStatus`, `TestCallTool_ContainerInspectMasksByDefault`
3. **스크립트의 실패 경로**: 임시 복사본에서 일부러 실패를 만들어 보았다. 세 경우 모두 1로 끝났다.
   - 하위 테스트 이름을 바꿨을 때 → 1 (`missing PASS: TestProtocolVersions_ListTools/2026-07-28`)
   - 테스트를 실패시켰을 때 → 1
   - `go.mod`의 버전을 바꿨을 때 → 1
4. **red (v1.3.1)**: 임시 복사본의 `go.mod`·`go.sum`을 3238210의 v1.3.1로 되돌려 보았다.
   - 그대로는 `unknown field ProtocolVersion` 때문에 컴파일되지 않는다.
   - 헬퍼의 옵션을 `nil`로 바꾸면 컴파일된다. 이때 `TestCallTool_MissingRequiredKeyIsError`는 세 경우 모두 `invalid params: …` 프로토콜 오류로 실패한다. 타입이 틀린 경우도 포함한다.
   - `TestProtocolVersions_ListTools`도 실패한다.
   - VERIFY.md의 Red/Green 설명과 맞는다.
5. **stdio 짧은 실제 확인 (LLD §6.3)**: 임시 폴더에 빌드한 바이너리로 했다. 결과가 VERIFY.md에 적힌 것과 같다.
   - (a) `2025-06-18`과 `2025-11-25`
     - `protocolVersion`이 보낸 값과 같다.
     - `tools 17`이다.
     - `list_containers`와 `orbstack_status`는 `isError False`이고 `error`가 없다.
     - `get_logs {}`는 `isError True`이고 `missing properties: ["container"]`를 돌려준다.
   - (b) `server/discover`
     - `supportedVersions`에 버전 5개가 있다.
     - `tools 17`이다.
     - `orbstack_status`는 `isError False`다.
6. **설계와 맞는가**
   - `go.mod`는 LLD §1의 목록과 같다. 임시 복사본에서 `go mod tidy`를 다시 돌려도 `go.mod`·`go.sum`이 바뀌지 않는다. `go mod verify`도 통과했다.
   - `main.go`, `docker/`, 도구 파일, README는 바뀌지 않았다. `tools/`에서 바뀐 것은 `schema_test.go`뿐이다. 그 안에서는 헬퍼 1개와 새 테스트 2개만 더해졌고, 기존 테스트 함수는 그대로다.
   - `CLAUDE.md` 한 줄과 #1 `VERIFY.md` 13번째 줄 메모는 LLD §5와 같다. 백틱만 정리했다.
   - 설계와 다른 곳은 세 가지다. 모두 PM이 반영하기로 정한 설계 검수 메모이고, VERIFY.md "설계와 다른 곳"에 적혀 있다.
     - 타입이 틀린 경우를 테스트 표에 더했다.
     - 스크립트가 `--- PASS` 줄을 확인한다.
     - CLAUDE.md 문장의 백틱을 정리했다.
7. **비밀·개인정보**: 바뀐 줄에서 비밀 패턴, 홈 경로, 이메일을 찾지 못했다. `.git/info/personal-patterns`에 걸리는 것도 0건이다.

## 메모 (반려 사유 아님)
- `verify/8_check.sh`는 `go test`가 실패하면 `set -e` 때문에 `out=$(…)`에서 바로 끝난다. 그래서 1로 끝나지만 실패 내용은 찍히지 않는다. 원인은 `go test` 명령을 다시 돌려 보면 된다.
- `TestCallTool_MissingRequiredKeyIsError`는 `res.Content`가 비어 있으면 `res.Content[0]`에서 panic이 난다. 테스트는 실패로 끝나므로 결과는 같다.
