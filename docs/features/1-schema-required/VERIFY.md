# VERIFY — #1 도구 스키마의 필수 필드가 설명과 다르다

## 실행
```sh
verify/1_check.sh          # 어디서 불러도 된다. 통과하면 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```

## 살펴볼 조건
- `TestToolsList_Required`: in-memory 서버의 `tools/list`가 도구 13개이고, 각 `required`가 LLD §4 표와 같다. `container_stats`는 `required` 없음, `container_inspect`는 `container`만.
- `TestCallTool_OptionalArgsOmitted`: `container_stats {}`, `container_inspect {"container":"mycontainer"}`가 프로토콜 오류 없이 `IsError: false`.
- `TestHandle*_Empty*`: 필수 인자가 `""`이면 LLD §2의 문장으로 오류를 돌려주고 docker를 한 번도 부르지 않는다(`mock.Calls()`가 빔). 오류는 등록 콜백이 `IsError: true`로 바꾼다(콜백은 바꾸지 않음).
- 키가 아예 없을 때는 SDK 프로토콜 오류(-32602) 그대로다(QUESTIONS 1 (가)). → #8(SDK v1.8.0)부터는 `IsError` 결과(텍스트 `validating "arguments": …`).
- `docker/`, `main.go`, `go.mod`, 도구 이름·설명·출력 형식은 바뀌지 않았다.

## 설계와 다른 곳
- 작업지시서 Task 1(red)과 Task 2(green)를 한 커밋으로 묶었다. 커밋마다 전체 확인을 통과시키기 위해서다. Task 1 테스트가 지금 코드에서 이슈의 이유(`required = [container section]`, `missing properties`)로 실패하는 것은 커밋 전에 확인했다.
- 빈 값 테스트의 공통 단언은 `tools/restart_service_test.go`의 `assertRequiredError` 하나로 모았다(테스트 코드만, 동작 차이 없음).
