# VERIFY — #37 `container_run`

## 실행
```sh
verify/37_check.sh          # 어디서 불러도 된다. 통과하면 0. Docker를 부르지 않는다
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```
`-v` 출력에 아래 22개 최상위 테스트가 모두 `--- PASS`여야 한다(하위 포함 53줄). `go test -run`은 맞는 테스트가 없어도 `ok`로 끝나므로 이름을 본다.
- `docker`: `TestCLIExecResult_StreamsAndExitCode`, `_ContextDeadline`, `_MissingBinary`, `TestMockExecResult`
- `tools`: `TestHandleContainerRun_WaitDefaults`, `_WaitAllOptions`, `_NonZeroExitIsResult`, `_DockerExit125IsError`, `_ExecFails`, `_TimeoutKills`, `_CanceledKillFails`, `_DefaultTimeoutInMessage`, `_TruncatesStreams`, `_Rejects`(하위 28), `_MountRootItself`, `_EnvValueNotEchoed`(하위 3), `_Detach`, `_DetachFails`, `TestTruncateOutput`, `TestRunSuffix_Default`, `TestToolsList_Required`, `TestCallTool_ContainerRun`

## 살펴볼 조건 (SRS AC)
- AC-1: `_WaitAllOptions`의 Mock 키가 LLD §4 "전부" 예와 같다(env 이름순, 마운트는 실제 경로). 0이 아닌 코드는 결과, 125는 오류.
- AC-2: `_Detach`는 `run -d --rm …`만 부르고(호출 1번, `Timeout: 1`이어도 kill 없음) 이름·ID를 돌려준다.
- AC-3: `_TimeoutKills`는 정확히 2번 부르고 두 번째가 `kill omcp-run-abcd1234`다. kill은 `context.WithoutCancel(ctx)`로 부른다.
- AC-4: `TestTruncateOutput`(정확한 표시 문장, UTF-8 글자 중간에서 안 끊음, 16384바이트는 그대로).
- AC-5: `_Rejects` 경우마다 `len(mock.Calls()) == 0`. `ſ`(U+017F)·`K`(U+212A) 경우는 소스에 Go 이스케이프로 적었다.
- AC-6: `_EnvValueNotEchoed`(결과, 125 오류, 시간 초과 오류) 그리고 `_Rejects`의 `A=B` 경우.
- AC-7: 도구 18개(`TestToolsList_Required`, `TestProtocolVersions_ListTools`), 필수는 `image`. README(도구 수, Control 표, Arguments 표, "Mount roots for `container_run`" 절)와 `CLAUDE.md`는 LLD §7 문구 그대로.
- AC-8 실제 확인(검증팀): `ORBSTACK_MCP_MOUNT_ROOTS`를 임시 폴더로 두고 임시 폴더에 빌드한 바이너리로, `image: alpine:3.20`, `pull: never`, `name_prefix: omcp-verify-37-…`.
  1. 마운트 → `cat`으로 읽기 → 호스트에서 고치기 → 다시 읽기 → 호스트에서 지우기 → 다시 읽기(코드 1, `No such file`이 결과로 옴). 폴더를 마운트한다(파일 하나 마운트는 편집기의 원자적 교체가 안 보임, SRS 참고).
  2. `detach: true`, `command: ["sleep","3600"]` → `container_exec`로 읽기 → `container_stop`(약 10초) 뒤 `docker ps -a --filter name=omcp-verify-37`이 비어 있다.
  - 사용자 컨테이너·Compose 프로젝트와 실제 클라이언트 설정 파일은 건드리지 않는다.

## 설계와 다르게 한 곳
없다. 참고만:
- TDD 순서 때문에 Task 2에서 `checkMount`의 절대 경로·실제 경로·루트 검사만 먼저 넣고, Task 3에서 LLD §3 나머지 단계(빈값, 쉼표·줄바꿈, `blockedPath`/`foldPath`)를 넣었다. 최종 코드는 LLD §3 순서 그대로다.
- `TestCallTool_HandlerErrorIsError`의 표(17개 도구)에는 `container_run`을 더하지 않았다. 작업지시서에 없다.
- 개발팀은 실제 Docker 확인을 하지 않았다(PM 지시, 검증팀이 함).
