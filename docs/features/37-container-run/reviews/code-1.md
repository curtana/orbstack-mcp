# 코드 검증 1회차 — #37 `container_run`

- 판정: **통과**
- 검증한 커밋: `3b7f491` (`feature/37-container-run`, 개발 38b27a7·599df3d·8015b86·02ae6e8·9df4584·3b7f491)
- 날짜: 2026-12-14
- 검증 장소: 분리 워크트리 `.claude/worktrees/verify-37-code-1`(끝나고 삭제), 실제 확인은 임시 폴더에 빌드한 바이너리(끝나고 삭제)

## 1. 전체 확인과 검증 함수
- `test -z "$(gofmt -l .)" && go vet ./... && go test -count=1 ./...` 통과.
- `verify/37_check.sh` 종료 0. 최상위 테스트 22개, `--- PASS` 53줄(VERIFY.md와 같음). FAIL·SKIP 없음.

## 2. 설계(LLD)와 코드 대조
모두 LLD와 같다.
- `checkMount` 1~8단계: 순서, 조건, 오류 문장, `--mount` 값(`type=bind,source=<실제 경로>,target=…[,readonly]`) 모두 LLD §3과 같다.
- `foldPath`·`blockedPath`: LLD §3 코드와 같다. 검사 단어도 같은 함수로 접는다. 4단계(정리한 경로)와 6단계(실제 경로) 모두 검사한다.
- 허용 루트 경계: `real == r || HasPrefix(real, r+"/")`라서 `root2` 같은 형제 폴더는 들어오지 않는다. `mountRoots`는 상대 경로와 없는 경로를 건너뛴다.
- 핸들러 검사 순서: image(빈값·`-` 시작) → network(`none`·`bridge`만) → pull(검사 안 함) → env 이름(정렬, 빈값·`=`) → 마운트 → 이름. 첫 실패에서 docker를 부르지 않는다.
- docker 인자 순서(LLD §4): `-d`는 `run` 바로 뒤, env는 이름순, 마운트는 받은 순서.
- 시간 초과와 취소: `errors.Is`로 DeadlineExceeded·Canceled를 가린다. 그 뒤 `Exec(context.WithoutCancel(ctx), "kill", name)`을 부르는데, `name`은 이번에 만든 이름 하나뿐이다. 그 밖의 오류는 `run failed: %w`, 125는 오류다.
- `truncateOutput`·`formatStreams`: LLD §5와 같다. `RuneStart`로 뒤로 물러나서 UTF-8 글자 중간에서 끊지 않는다.
- env 값: 머리말(`Container … exited`/`Started container …`)과 오류 문장에 인자 목록이 들어가지 않는다. `CLI.ExecResult` 오류에는 `args[0]`만 들어간다.
- `ExecResult` 추가: `docker/executor.go`·`cli.go`·`mock.go`에 추가한 것뿐이다. 기존 `Exec`/`ExecCombined`와 기존 테스트는 바뀌지 않았다(`cli_test.go`는 새 테스트만 더함, `schema_test.go`는 필수 표 1줄, 17→18, 새 `TestCallTool_ContainerRun`만 바뀜). Mock의 `On`/`OnResult` 키는 서로 찾지 않는다.
- 문서: README(18 tools, Control 표, Arguments 표, "Mount roots for `container_run`" 절)와 `CLAUDE.md`(18개, `ExecResult`·`OnResult`, Key Design Decisions 한 줄)가 LLD §7 문구와 같고 코드와도 맞다. 도구 설명은 LLD §6과 같다.
- `tools/list`(새로 빌드한 바이너리): 도구 18개. `container_run`의 필수는 `["image"]`, `mounts` 항목의 필수는 `["host","container"]`, 속성 11개는 LLD §1과 같다.

## 3. 실제 Docker 확인 (VERIFY.md AC-8)
조건: 임시 폴더에 빌드한 바이너리를 stdio로 띄웠다(입력은 열어 둠). `ORBSTACK_MCP_MOUNT_ROOTS`는 임시 루트, `alpine:3.20`, `pull: never`, `name_prefix: omcp-verify-37-…`.

| # | 확인 | 결과 |
|---|---|---|
| 1 | 폴더 마운트(ro) + `cat` | `exited with code 0`, stdout `v1`. env 표지 값은 결과에 없음 |
| 2a | 호스트에서 그 자리에서 고침 → 곧바로 다시 읽기 | 곧바로 읽으면 `v2-`(옛 크기에서 잘림, 메모 M1, 도구 없이도 재현). 0.3초 넘게 기다린 뒤 읽으면 10번 모두 고친 내용이 보임 |
| 2b | 새 파일을 쓰고 이름 바꾸기(원자적 교체) → 다시 읽기 | `v3-replace`. 폴더 마운트라 보임 |
| 2c | 호스트에서 지움 → 다시 읽기 | `exited with code 1`, stderr `No such file or directory`. 결과로 옴(IsError 아님) |
| 3 | `detach: true`, `sleep 300`, `timeout: 1` → `container_exec` 3번 → `container_stop` | 이름·ID와 다음 도구 안내가 옴. 읽기 2번에 호스트 변경(v4→v5)이 보임. ro라서 쓰기는 `Read-only file system`. stop은 약 12초 걸렸고 그 뒤 컨테이너 없음. timeout 1이어도 kill하지 않음 |
| 4 | `timeout: 2`, `echo started; sleep 30` | 약 2초 뒤 IsError `run timed out after 2 seconds; killed container omcp-verify-37-f-… (removed by --rm)`, 부분 stdout `started`. 그 뒤 컨테이너 없음 |
| 4b | 실행 중 `notifications/cancelled` | 컨테이너가 kill되어 없어짐 |
| 5 | 거절(가짜 `docker`를 PATH 앞에 두고 호출 기록을 봄) | 다음 경우 모두 IsError로 거절됐다. 루트 밖(절대 경로, `..`), 밖을 가리키는 심볼릭 링크, `.secrets`·`.SECRETS`·`.ſecrets`(임시 루트 안의 시험용 빈 폴더), `/var/run/docker.sock`·OrbStack 소켓 경로(읽지 않고 이름 검사만), `docker.socK`(U+212A), 쉼표(host·container), 줄바꿈, 상대 경로, 없는 경로, 대소문자가 루트와 다른 경로, `network: host`, `image: -v`, env 이름 `A=B`(값은 오류에 없음). **가짜 docker 호출 0번** |
| 6 | 환경 변수 없음 / 빈값 | 마운트 요청은 `mounts are refused: ORBSTACK_MCP_MOUNT_ROOTS is not set`. 마운트 없는 요청은 실제 docker로 `hello`, 코드 0 |
| 추가 | 125, network, read_only·user, 자르기, 루트 자체 | 없는 이미지는 IsError `docker exit code 125` + docker stderr(env 표지 값 없음). 기본 network는 `lo`만 있음. `bridge`+`read_only`+`user 10001`은 `id -u`=10001, `touch /`가 Read-only. stdout 16383바이트 + `가`는 `showed 16383 of 16387 bytes`로 글자 앞에서 끊김. 루트 자체를 마운트할 수 있음 |

정리: 남은 `omcp-verify-37*` 컨테이너 0개. 검증 워크트리와 임시 폴더(바이너리, 임시 루트, 가짜 docker)는 지웠다. 사용자 컨테이너·Compose 프로젝트, 실제 클라이언트 설정, 사용자의 실제 `.secrets`는 건드리지 않았다.

## 4. 비밀·개인정보
바뀐 줄에 개인 표지 패턴(`.git/info/personal-patterns`)에 걸리는 것이 없다. 비밀처럼 보이는 줄은 README 예시 경로 `/Users/you/…`와 시험용 가짜 값(`omcp-secret-value`)뿐이다.

## 메모 (반려 사유 아님)
- M1 (사용자 시험에 알릴 것, 도구와 무관): 호스트에서 파일을 **그 자리에서** 고치고(크기가 커짐) 곧바로(1초 안) 새 컨테이너로 읽으면, OrbStack 파일 공유가 옛 크기를 잠시 기억해 내용이 옛 길이에서 잘려 보일 때가 있다. 예: `v1\n`을 `v2-edit\n`으로 고치면 `v2-`만 보인다. 도구 없이 `docker run --rm … cat`만 써도 5번 중 3번 재현됐다. 0.3초나 1초 기다리면 10번 모두 맞게 읽혔다. SRS "참고" 절처럼 사용자에게 알려 줄 만하다.
- M2: 시간 초과가 이미지 pull(`pull: missing`/`always`) 도중에 걸리면 `docker kill`은 `No such container`로 실패하고 그 사실을 오류에 적는다. pull이 끝난 뒤 컨테이너가 만들어질 수 있는지는 SRS 범위 밖의 create/start 틈과 같은 종류다. 시험은 `pull: never`로 하면 된다.
- M3: `TestCallTool_HandlerErrorIsError` 표에는 `container_run`이 없다(VERIFY.md에 적힌 대로 작업지시서에 없음). `TestCallTool_ContainerRun`이 IsError 경로를 따로 다룬다.
- M4: 없는 경로의 오류에는 `EvalSymlinks`의 `lstat <경로>` 문장이 붙는다. 클라이언트가 준 경로라서 새는 것은 없다.
