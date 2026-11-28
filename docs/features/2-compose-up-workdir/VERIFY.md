# VERIFY — #2 compose_down 뒤에 compose_up이 항상 실패한다

## 실행
```sh
verify/2_check.sh          # 어디서 불러도 된다. 통과하면 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```

## 살펴볼 조건 (SRS AC-1 ~ AC-5)
- AC-1 `TestHandleComposeUp_WorkingDir`: `working_dir`를 주면 docker 호출은 `compose --project-directory /home/user/myproject -p myproject up -d web` 하나뿐이다(`ps`·`inspect` 없음, `mock.Calls()` 길이 1).
- AC-2 `working_dir` 없을 때의 기존 `TestHandleComposeUp_*`·`TestHandleComposeDown_*`는 고치지 않고 통과한다(찾기 호출·docker 인자·출력 그대로).
- AC-3 `TestHandleComposeUp_ProjectNotFound`: 문장에 `no containers found`와 `working_dir`가 있고 `errors.Is(err, errNoProjectContainers)`. `TestHandleComposeDown_ProjectNotFound`: `no containers found`는 있고 `working_dir`는 없다.
- AC-4 `TestToolsList_Required`: 기대 표를 바꾸지 않았고 `compose_up`의 `required`는 `project`뿐이다.
- AC-5 README `compose_up` 줄, `CLAUDE.md` Compose project discovery 줄, 도구 설명이 LLD §5·§7 문장과 같다.
- `compose_down`에는 `working_dir`가 없다(QUESTIONS 1 (가)). `docker/`, `main.go`, `go.mod`, `tools/register.go`, `tools/schema_test.go`는 바뀌지 않았다.

## 설계와 다른 곳
- Task 1, Task 2 모두 실패 테스트(red)와 구현(green)을 한 커밋으로 묶었다. 테스트만 넣으면 빌드가 깨져(`WorkingDir`·`errNoProjectContainers` 없음) 커밋마다 전체 확인을 통과시킬 수 없어서다. 커밋 전에 필드·sentinel만 먼저 더해 테스트가 동작 이유로 실패하는 것을 확인했다(Task 1: `ps` 호출 시도, Task 2: 안내 문장 없음·`errors.Is` 거짓).
- 그 밖에 설계와 다르게 한 곳은 없다.
