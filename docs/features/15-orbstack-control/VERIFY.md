# VERIFY — #15 OrbStack 제어 도구 (orbstack_status, container_start/stop, compose_service)

## 실행
```sh
verify/15_check.sh          # 어디서 불러도 된다. 통과하면 0 (테스트 24개 PASS)
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```

## 살펴볼 조건 (Mock 테스트)
- `docker/`: `TestNewCLINames`(`docker`·`orbctl`), `TestCLIExec_MissingBinaryNamedInError`(오류 문장에 바이너리 이름 `omcp-missing-binary-15 status`, `Exec`·`ExecCombined` 둘 다). docker의 오류 문장은 전과 같다(`docker <첫 인자>: …`).
- `orbstack_status`: orb Mock에 `status`·`version`·`list`, docker Mock에 `system df` 순서로 부른다. `_Running`은 출력 순서, `_WithMachines`는 목록 그대로. `_Stopped`는 orb 호출 1번·docker 호출 0번이고 오류에 `orbctl status failed`·`Stopped`. `_VersionFails`는 orb 2번·docker 0번. `_DiskUsageFails`는 `docker system df failed`.
- `container_start`/`container_stop`: 정확히 `start web`/`stop web` 한 번만 부른다. 빈 값은 호출 없이 `container name or ID is required`. 실패는 `start failed`/`stop failed` + docker 오류 그대로.
- `compose_service`: 인자 배열은 `compose --project-directory <dir> -p <project>` 뒤에 `up -d --no-deps <svc>` / `stop <svc>` / `restart --no-deps <svc>`(마지막 호출 비교). `working_dir`이 있으면 `ps`·`inspect` 없이 호출 1번. 빈 project·service·action, `down`·`Up` 같은 action은 호출 0번. 컨테이너가 없으면 `no containers found` + `pass working_dir`. compose 실패는 `compose <action> failed`.
- `TestToolsList_Required`: 도구 17개, `orbstack_status`는 required 없음, `container_start`·`container_stop` `container`, `compose_service` `project`·`service`·`action`(`working_dir`는 선택).
- `TestCallTool_OrbstackStatus`: MCP 경유 빈 인자 호출이 orb Mock을 써서 `Status: Running`을 돌려준다(docker/orb Mock을 바꿔 넣으면 실패하는 것을 개발 중에 한 번 확인).
- 도구 설명·인자 설명·README 표와 Arguments 행·Prerequisites·`CLAUDE.md` 문장이 LLD §3~§5·§8과 같다. `docker/mock.go`, `Executor` 메서드, 기존 13개 도구 파일, `go.mod`는 바뀌지 않았다.

## 짧은 실제 확인 (SRS AC-6)
먼저 `docker pull alpine:3.20`(공식 이미지, 이 Mac에는 개발 중에 받아 두었다). 이 이미지만 `--pull never`/`pull_policy: never`로 쓴다. 임시 폴더에 `go build -o <tmp>/orbstack-mcp .`로 빌드한 바이너리를 stdio로 부른다(initialize → notifications/initialized → tools/call, 끝에 `sleep 1` 또는 응답을 받을 때까지 대기).
1. `orbstack_status` `{}` → `Status: Running`, 버전, `No machines.`, df 표(읽기만).
2. `docker run -d --pull never --name omcp-verify-15-c alpine:3.20 sleep 600`(`--rm` 없음) → `container_stop` → `Stopped container omcp-verify-15-c`, 상태 `exited` → `container_start` → `Started container omcp-verify-15-c`, 상태 `running` → `docker rm -f omcp-verify-15-c`.
3. 임시 폴더에 프로젝트 `omcp-verify-15`(서비스 `a`, `b`; `b`는 `depends_on: a`에 `restart: true`; `alpine:3.20`, `pull_policy: never`, `command: sleep 600`)를 `docker compose -p omcp-verify-15 up -d` → `compose_service` `restart a` 뒤 `b`의 `StartedAt` 그대로 → `stop a` 뒤 `b` running → `up b` 뒤 `a`는 exited 그대로 → `docker compose -p omcp-verify-15 down`.

개발 중 결과(2026-12-01, 위 순서 그대로): 1 통과(OrbStack 2.2.5, 머신 없음). 2 통과(`exited`→`running`, 없는 이름은 `IsError`와 `No such container`). 3 통과(`restart a`·`stop a`·`up b` 모두 `b`의 `StartedAt` 불변·`a` 그대로 exited, 이어서 `up a`로 `a`만 다시 시작). 컨테이너·네트워크·임시 폴더·바이너리는 지웠다.

## 설계와 다른 곳
- `TestToolsList_Required`의 기대 표 줄(WORK_ORDER Task 6)은 도구를 등록한 Task 3·4·5 커밋에 각각 넣었다. 등록만 하면 이 테스트가 "unexpected tool"로 깨져 커밋마다 전체 확인을 통과시킬 수 없어서다. Task 6 커밋에는 `TestCallTool_OrbstackStatus`만 있다.
- Task 3~5의 실패 테스트는 빈 핸들러(빈 문자열·nil)를 먼저 두고 돌려 모두 실패하는 것을 본 뒤 구현과 한 커밋으로 묶었다(테스트만 넣으면 빌드가 깨짐). Task 1도 테스트가 빌드 실패로 먼저 깨지는 것을 보고 구현과 한 커밋으로 묶었다.
- `TestCallTool_OrbstackStatus`는 쓰자마자 통과했다(핸들러는 Task 3에 있음).
- 그 밖에 설계와 다르게 한 곳은 없다.
