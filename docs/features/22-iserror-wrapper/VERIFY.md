# #22 VERIFY — 도구별 IsError 래퍼 걷어내기

설계 문서 없음(이슈 본문이 작업지시).

## 실행
```sh
./verify/22_check.sh                       # 서버 경유 오류·성공 경로 테스트, 성공 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

## 살펴볼 조건
- `tools/*.go`의 register 함수 17개가 핸들러 오류를 `return nil, nil, err`로 돌려준다. `grep -rn "IsError: true" tools`가 비어 있다.
- `TestCallTool_HandlerErrorIsError`(tools/schema_test.go): 도구 17개를 in-memory 서버로 불러 핸들러 오류를 낸다. 결과가 `IsError: true`, `TextContent` 하나, 텍스트가 핸들러 오류 문장과 같고, `StructuredContent`가 없다.
- 성공 경로는 바꾸지 않았다(`TestCallTool_OrbstackStatus`, `TestCallTool_ContainerInspectMasksByDefault`, `TestCallTool_OptionalArgsOmitted`).
- SDK 근거(go-sdk v1.8.0, `$(go env GOMODCACHE)/github.com/modelcontextprotocol/go-sdk@v1.8.0/mcp`):
  - `server.go:420` 핸들러 호출. `:427` 오류가 `*jsonrpc.Error`(타입 단언, 감싼 오류는 해당 없음)일 때만 JSON-RPC 오류. 나머지는 `:432` `errRes.SetError(err)` 뒤 곧바로 반환(`:468` StructuredContent 설정에 닿지 않음).
  - `protocol.go:337` `SetError`: Content가 비어 있으면 `TextContent{Text: err.Error()}` 하나, `IsError = true`.
  - 도구 핸들러의 오류는 모두 `fmt.Errorf`/`errors.New` 또는 `docker.CLI`의 `fmt.Errorf`라 `*jsonrpc.Error`가 아니다.

## 한 번만 한 확인
- 새 테스트는 래퍼가 있던 코드에서도 통과했다(동작 보존 확인용). `list_containers`의 오류 반환을 임시로 다른 결과로 바꾸면 IsError·텍스트 두 곳에서 실패하는 것을 보고 되돌렸다.

## 설계와 다르게 한 곳
- 없음. `docs/HANDOFF.md` "메모"의 래퍼 항목은 배포팀 문서이고 운영(v0.4.0)에는 래퍼가 남아 있으므로 고치지 않았다. 릴리스 때 배포팀이 지운다.
