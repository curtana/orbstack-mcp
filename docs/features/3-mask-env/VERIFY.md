# VERIFY — #3 container_inspect가 환경 변수 값을 그대로 LLM에 보낸다

## 실행
```sh
verify/3_check.sh          # 어디서 불러도 된다. 통과하면 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```

## 살펴볼 조건 (SRS AC-1 ~ AC-5)
- `TestMaskEnvEntry`: `DB_PASSWORD=s3cret`→`DB_PASSWORD=***`, `EMPTY=`→`EMPTY=***`, `OPTS=a=b`→`OPTS=***`, `NOEQ`→`NOEQ`.
- 기본 인자에서 `Config.Env` 값이 나오지 않는다: `TestHandleContainerInspect_EnvSection`(env), `_AllSection`(all), `_DefaultSection`(section 생략)에 `1.25.0`·`hello`(+ env·all은 `/usr/local/sbin`)가 없고 `KEY=***`가 있다. all에서 다른 필드(`/host/data`, `abc123`)는 그대로다.
- `show_env_values: true`이면 지금 출력대로 값이 나온다: `_EnvSectionShowValues`, `_AllSectionShowValues`.
- `TestCallTool_ContainerInspectMasksByDefault`: MCP로 `{"container","section":"env"}`만 보내면(bool 0값) 가려진다.
- `TestToolsList_Required`·`TestCallTool_OptionalArgsOmitted`: `tools/schema_test.go`를 바꾸지 않았고 `container_inspect`의 `required`는 `container`뿐이다.
- `all` 경로에 원문 JSON으로 물러서는 길이 없다: `formatAllSection`은 핸들러가 파싱한 `inspectData`를 받고, 직렬화 실패 때 `failed to format inspect JSON: %w` 오류를 돌려준다. `docker inspect` 원문 `out`은 `json.Unmarshal`에만 쓰인다.
- 도구 설명·인자 설명·README 94행·`CLAUDE.md` Key Design Decisions 줄이 LLD §1·§5·§8 문장과 같다. 명령줄·라벨·healthcheck는 가리지 않는다(QUESTIONS 1 (가)). `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`, ports·volumes·network 출력은 바뀌지 않았다.

## 설계와 다른 곳
- Task 1~3은 실패 테스트(red)와 구현(green)을 한 커밋으로 묶었다. 테스트만 넣으면 빌드가 깨져(`maskEnvEntry`·`ShowEnvValues` 없음) 커밋마다 전체 확인을 통과시킬 수 없어서다. 커밋 전에 빈 `maskEnvEntry`(그대로 돌려줌)·필드만 먼저 더해 테스트가 동작 이유로 실패하는 것을 확인했다(Task 1: 값이 안 가려짐, Task 2: env에 값이 그대로, Task 3: all·기본 섹션에 값이 그대로).
- Task 4의 `TestCallTool_ContainerInspectMasksByDefault`는 쓰자마자 통과했다. 가림은 Task 2·3에서 이미 기본이므로, 이 테스트는 MCP 경유 0값을 지키는 회귀 테스트다.
- 실제 Docker 확인은 하지 않았다(이번 지시: 컨테이너를 건드리지 않음). `Config.Env`만 값을 담는다는 확인은 설계 HLD와 design-1 보고서에 있다.
- 그 밖에 설계와 다르게 한 곳은 없다.
