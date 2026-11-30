# HLD — #15 OrbStack 제어 도구 추가

## 구성 요소
```
main.go → mcp.Server
  docker.NewCLI()        (docker)  ┐
  docker.NewOrbctlCLI()  (orbctl)  ┴→ tools.RegisterAll(server, exec, orb)
tools/
  orbstack_status.go        orbstack_status          (orb: status·version·list, exec: system df)
  container_start_stop.go   container_start, container_stop   (exec)
  compose_service.go        compose_service          (exec, discoverWorkDir 재사용)
docker/
  cli.go   CLI에 실행할 바이너리 이름(name)을 둔다. NewCLI → "docker", NewOrbctlCLI → "orbctl"
```
- 도구 경계: `tools/`는 인자 검사, 인자 배열 만들기, 출력 모으기만 한다. `docker/`는 `Executor`로 바이너리를 실행만 한다. 바뀌지 않는 것: `Executor` 인터페이스(메서드 둘), `Mock`, 기존 13개 도구의 핸들러·인자·출력.
- `RegisterAll`은 두 번째 실행기 `orb docker.Executor`를 받는다. `orbstack_status`만 쓴다.

## 데이터 흐름
### `orbstack_status`
```
orb.ExecCombined("status")  실패 → error "orbctl status failed: …(Stopped 등 출력 포함)"  (멈춤)
orb.Exec("version")         실패 → error                                              (멈춤)
orb.Exec("list")            실패 → error, 빈 값 → "No machines."                       (멈춤)
exec.Exec("system", "df")   실패 → error
→ "Status: …\n\nVersion:\n…\n\nMachines:\n…\n\nDocker disk usage:\n…"
```
`status`만 `ExecCombined`인 까닭: `orbctl status`는 꺼져 있으면 종료 코드 1·2로 끝나고, `CLI.Exec`는 실패 때 stderr만 오류에 담는다. stdout·stderr를 합쳐 받으면 `Stopped`·`Starting`이 어느 쪽에 찍혀도 오류 문장에 들어간다.

### `container_start`·`container_stop`
```
container == "" → error (docker 호출 없음)
exec.Exec("start"|"stop", container) 실패 → error "start failed: …" / "stop failed: …"
→ "Started container <c>" / "Stopped container <c>"
```

### `compose_service`
```
project·service·action 검사 (빈 값, action ∉ {up, stop, restart}) → error (docker 호출 없음)
workDir = working_dir || discoverWorkDir(project)   ← compose_up과 같음
exec.ExecCombined("compose", "--project-directory", dir, "-p", project, <action 인자…>, service)
→ "Compose service \"<s>\" in project \"<p>\": <action> done (workdir: <dir>)\n<compose 출력>"
```

## compose 서비스 범위 (Compose v5.5.0 도움말과 docker/compose 소스로 확인)
- `up <svc>`: 기본으로 `depends_on`의 서비스도 만들고 시작한다. `--no-deps`("Don't start linked services")로 그 서비스만. 그 서비스의 컨테이너는 설정이 바뀌었으면 다시 만들어지고, 이미지가 없으면 받거나 빌드하며, 프로젝트 네트워크가 없으면 만든다. 모두 그 서비스를 띄우는 데 필요한 것이고 다른 컨테이너는 건드리지 않는다.
- `restart <svc>`: 소스(`pkg/compose/restart.go`)는 지정한 서비스에 **기대는** 서비스(`depends_on`의 `restart: true`)까지 고른다. `--no-deps`("Don't restart dependent services")면 먼저 지정한 서비스로 프로젝트를 좁혀서 그 서비스만 다시 시작한다.
- `stop <svc>`: 소스(`pkg/compose/stop.go`)는 역의존 순서로 돌되 지정 목록에 없는 서비스는 건너뛴다. 그래서 그 서비스만 멈춘다. `--no-deps` 플래그는 없다.
- 실제 동작은 짧은 실제 확인(SRS AC-6)에서 일회용 프로젝트로 본다.

## 선택한 방식
1. **orbctl 실행: `CLI`에 바이너리 이름을 두고 실행기 두 개를 넘긴다.** `Executor` 인터페이스와 `Mock`은 그대로이고, 테스트는 docker용·orbctl용 `docker.NewMock()`을 따로 만든다. 같은 하위 명령 이름(`version`)이 두 바이너리에 있어도 Mock 키가 섞이지 않는다. 도구가 어느 바이너리를 부르는지 핸들러 시그니처로 드러난다.
2. **`orbctl`이 없는 환경**: 따로 찾지 않는다. `exec.CommandContext`가 "executable file not found"로 실패하고, 그 오류가 `orbstack_status`의 오류가 된다. 다른 도구는 `orbctl`을 부르지 않는다. `main.go`에서 미리 찾거나 도구 등록을 빼지 않는다(사전 확인을 더하지 않는다).
3. **`orbstack_status`는 앞에서 실패하면 멈춘다.** 실패한 명령의 오류를 그대로 돌려준다는 원칙 그대로이고, OrbStack이 꺼져 있으면 `orbctl list` 같은 명령이 OrbStack을 깨우는지 따질 일이 없다(SRS 열린 질문 1).
4. **orbctl·df 출력은 텍스트 그대로**(앞뒤 공백만 다듬음). 표를 다시 짜지 않는다. LLM이 읽기에 충분하다.
5. **컨테이너 start/stop은 한 파일·한 등록 함수**(`compose_up_down.go`와 같은 모양). 인자 구조체는 하나를 같이 쓴다(필드가 `container` 하나로 같음).
6. **`compose_service`는 `discoverWorkDir`과 `working_dir` 규칙을 `compose_up`과 똑같이** 쓴다. `compose_up` 코드는 고치지 않는다.
7. **`up`은 `-d`**(MCP 호출이 붙잡히지 않게, `compose_up`과 같음), `up`·`restart`는 `--no-deps`(SRS 열린 질문 3).

## 버린 방식
- `Executor`에 `ExecOrbctl` 같은 메서드 더하기: 모든 구현(`CLI`, `Mock`)이 orbctl을 알아야 하고, Mock 키에 바이너리 구분을 넣어야 한다(`version`이 겹침). 바뀌는 곳이 더 많다.
- 핸들러에서 `os/exec`로 `orbctl` 직접 실행: Mock으로 시험할 수 없다.
- `orb` 이름으로 실행: 같은 바이너리지만 `orb <명령>`은 Linux 머신에서 명령을 돌리는 뜻도 있다. 이름이 분명한 `orbctl`을 쓴다.
- `orbctl list -f json`을 파싱해 표로 다시 짜기: 머신 0개인 이 Mac에서 머신 필드 모양을 확인할 수 없고, 텍스트로 충분하다.
- `orbctl status` 실패를 종료 코드로 해석해 정상 결과로 내기: `Executor`가 실패 때 출력을 돌려주도록 바꿔야 한다(SRS 열린 질문 1 (나)).
- 한 명령이 실패해도 나머지를 계속 모으기: 실패를 숨기고, OrbStack이 꺼진 상태에서 다른 명령을 부르게 된다.
- `compose_service`가 서비스 여러 개 받기: 요청은 서비스 하나다. 여러 개 올리기는 `compose_up`의 `services`가 한다.
- `compose_service`의 `restart`를 `docker restart <컨테이너>`로: 서비스 이름에서 컨테이너를 찾는 코드가 더 들고 compose 동작과 달라진다.
- 컨테이너가 compose 소속인지, 이미 돌고 있는지 먼저 보기: 사전 확인. docker의 결과를 그대로 돌려준다.

## 테스트 경계
- 핸들러 단위 테스트는 `docker.NewMock()`로 한다. `orbstack_status`는 Mock 둘(orb, docker). "부르지 않는다"는 `mock.Calls()` 길이로 본다.
- `docker/`에 작은 테스트 하나: 없는 바이너리 이름으로 `CLI.Exec`가 그 이름을 담은 오류를 내는지(실제 docker·orbctl을 부르지 않는다).
- `tools/schema_test.go`: 기대 표에 도구 4개를 더하고 `connectTestClient`가 orbctl용 Mock도 넘기게 한다. MCP 경유로 `orbstack_status`를 빈 인자로 부르는 테스트 하나.
