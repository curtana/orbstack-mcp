# HLD — #3 container_inspect가 환경 변수 값을 그대로 LLM에 보낸다

## 구성 요소
- `tools/container_inspect.go`만 바뀐다: `containerInspectArgs`에 `ShowEnvValues`, 가리기 함수 `maskEnvEntry`·`maskEnvList`, `formatEnvSection`·`formatAllSection`의 인자, 도구 설명.
- `docker/`(`Executor`, `Mock`), `main.go`, `tools/register.go`, `go.mod`, 다른 도구는 바뀌지 않는다. 도구 수(13)도 그대로다.
- 스키마는 지금처럼 `mcp.AddTool`이 args 구조체에서 만든다.

## 데이터 흐름
```
handleContainerInspect
  container == ""   → error "container name or ID is required" (그대로)
  docker inspect <container> (Exec, 그대로) → []map[string]any 로 파싱 (그대로)
  section
    env        → formatEnvSection(data[0], show)   : 항목마다 show ? 그대로 : maskEnvEntry
    all / ""   → formatAllSection(inspectData, show): show가 아니면 각 원소의 Config.Env를 maskEnvList로 바꾼 뒤 MarshalIndent
    ports·volumes·network → 그대로
```
`all`은 핸들러가 이미 파싱한 `inspectData`를 받는다. 지금처럼 원래 문자열을 다시 파싱하지 않으므로, 파싱·직렬화 실패 때 원래 JSON(값 포함)으로 물러서는 길이 없다. 직렬화가 실패하면 오류를 돌려준다.

출력 순서: 지금 `formatAllSection`도 `any`로 파싱해 다시 직렬화하므로 키가 알파벳 순이다. `map[string]any`를 직렬화해도 같은 순서·같은 들여쓰기(`"", "  "`)라 `show_env_values: true`의 출력은 지금과 같다.

## docker inspect 확인 (Docker Engine 29.8.2)
`docker run -d --rm --pull never --name omcp-design-3 -e FOO=<값> -e EMPTYV= -e NOEQ alpine:latest sleep 60`로 띄운 일회용 컨테이너를 `docker inspect`하고 바로 지웠다. 모든 문자열 필드에서 넣은 이름·값을 찾았다.
- 나온 곳은 `Config.Env` 하나뿐이다: `FOO=<값>`, `EMPTYV=`, `NOEQ`, 그리고 이미지의 `PATH=…`.
- `HostConfig`, `Config.Labels`, `Args`, `NetworkSettings`, `Mounts` 등에는 환경 변수가 없다. 그래서 `all`에서 가릴 곳은 `Config.Env`다.
- `=` 없는 항목(`NOEQ`)이 실제로 나오므로 그 경우를 정한다(그대로 둔다. 키뿐이고 값이 없다).
- 명령줄(`Path`·`Args`·`Config.Cmd`·`Config.Entrypoint`)과 `Config.Labels`에는 사용자가 넣은 문자열이 그대로 나온다. 환경 변수는 아니므로 이번 범위 밖이다(SRS, QUESTIONS.md 1).

## 선택한 방식
1. 인자 이름 `show_env_values`(bool, 기본 false). 무엇을 켜는지 이름으로 드러나고, Go의 0값이 곧 안전한 기본(가림)이다.
2. 가리는 모양 `KEY=***`. 키는 남겨 어떤 변수가 있는지는 디버깅에 쓸 수 있게 하고, 값은 빈 값까지 똑같이 `***`로 바꿔 길이·빈 값 여부도 드러내지 않는다. 첫 `=`에서 자른다(값에 `=`가 있어도 키만 남음). `=`가 없으면 그대로.
3. `env`와 `all`이 같은 `maskEnvEntry`를 쓴다. 두 곳의 모양이 어긋나지 않는다.
4. `all`은 파싱한 구조에서 `Config.Env`만 바꾼 뒤 직렬화한다. 다른 필드는 손대지 않는다.

## 버린 방식
- 이름 패턴(`TOKEN`, `PASSWORD` …)에 걸리는 값만 가리기: 사용자가 고르지 않았다((다)). 빠뜨리는 이름이 생긴다.
- 빈 값은 `KEY=`로 그대로 두기: 규칙이 하나 늘고, 빈 값 여부도 값에 대한 정보다. 필요하면 `show_env_values: true`로 본다.
- 값 길이나 앞 몇 글자 보이기(`KEY=ab***`): 값의 일부가 샌다.
- `all`에서 원래 JSON 문자열을 정규식으로 바꾸기: JSON 구조를 깨기 쉽고, 다른 필드의 같은 문자열까지 바꿀 수 있다.
- `all`에서 `Config.Env`를 통째로 빼기: 어떤 변수가 있는지(이름)는 디버깅에 쓸모가 있고 `env`와 모양이 어긋난다.
- 출력에 "값을 가렸다"는 안내 줄 더하기: `all`은 JSON이라 끼울 자리가 없고, 도구·인자 설명으로 충분하다. 출력 형식을 그대로 둔다.

## 테스트 경계
- 핸들러 단위 테스트(`docker.NewMock()`, 키 `inspect mycontainer`, 픽스처 `inspectJSON` 그대로). 가린 결과에 값 문자열이 **없는지**를 본다.
- `maskEnvEntry` 표 테스트로 세 모양(`=` 있음·빈 값·`=` 없음)과 값 속 `=`를 본다.
- MCP 경유 테스트 하나(`connectTestClient`)로 인자를 생략하면 가려지는지(bool 0값) 본다.
- 스키마: `tools/schema_test.go`의 `required` 기대 표는 그대로(`container_inspect`: `container`). `show_env_values`에 `omitempty`를 빠뜨리면 이 테스트가 잡는다.
