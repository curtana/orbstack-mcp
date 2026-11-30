# 코드 검증 1회차 — #15 OrbStack 제어 도구

- 판정: **통과**
- 검증한 커밋: `b8baf39` (`feature/15-orbstack-control`)
- 날짜: 2026-12-01
- 방법: 분리 HEAD 검증 워크트리 `.claude/worktrees/verify-15-1`에서 검증했다. 빌드와 실제 확인은 그 밖의 임시 폴더에서 했다. 워크트리와 임시 폴더는 끝난 뒤 지웠다.

## 결과

| 항목 | 결과 |
|---|---|
| 전체 확인 `test -z "$(gofmt -l .)" && go vet ./... && go test ./...` | 통과 |
| `verify/15_check.sh` | 종료 0, `--- PASS` 24개 |
| Task 커밋 7개(`6db465f`~`70f3a1d`)를 하나씩 checkout해 전체 확인 | 모두 통과 |
| 바꾸지 않을 파일(`docker/mock.go`, `go.mod`/`go.sum`, 기존 13개 도구 파일과 그 테스트) | 바뀌지 않음. `schema_test.go`만 LLD대로 바뀜 |
| 코드·테스트와 LLD §1~§7 대조 | 시그니처, args 태그, docker 인자 배열, 오류 문장, 출력 형식, Description이 모두 같다 |
| `tools/list`(임시 폴더에 빌드한 바이너리) | 도구 17개. required: `orbstack_status` 없음, `container_start`·`container_stop` `["container"]`, `compose_service` `["project","service","action"]`(`working_dir`는 선택) |
| `compose_service` 주의 문장 | Description 끝 문장이 LLD §5와 글자 그대로 같다: `up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.` README 행에도 들어 있다 |
| orbctl 없는 환경(PATH에 `docker`만) | `orbstack_status`만 IsError: `orbctl status failed: orbctl status: exec: "orbctl": executable file not found in $PATH: `. 같은 PATH에서 `list_containers`는 정상 |
| 빈 값(MCP 경유) | `container_start {"container":""}` → IsError `container name or ID is required`. `compose_service`의 빈 `project`/`service` → `project is required`/`service is required`. `action:"down"` → `unknown action "down"…`. 필수 키가 아예 없으면 SDK가 스키마 검사에서 `-32602 missing properties`로 거절한다 |
| 컨테이너가 없는 프로젝트 | `no containers found … ; pass working_dir (…)` |
| 비밀·개인정보 | 바뀐 줄에서 비밀 패턴과 `.git/info/personal-patterns` 표지 모두 0건 |
| README·CLAUDE.md | 도구 수 17, Control·OrbStack 표, Arguments 4행, Prerequisites, CLAUDE.md의 Overview·Architecture·Entry point·`docker/`·Key Design Decisions 문장이 LLD §8 및 코드와 같다 |

## 실제 확인 (VERIFY.md 3단계, 이미지 `alpine:3.20`만 사용)
1. `orbstack_status {}`: `Status: Running`, 버전 2.2.5, `No machines.`, df 표가 나왔고 IsError가 아니다. **통과**
2. `omcp-verify-15-c`: `container_stop` → `Stopped container omcp-verify-15-c`, 상태 `exited`. `container_start` → `Started container omcp-verify-15-c`, 상태 `running`. 없는 이름 → IsError, 문장에 `No such container`. **통과**
3. 프로젝트 `omcp-verify-15`(`a`, `b`. `b`는 `depends_on: a`, `restart: true`). `working_dir` 없이 컨테이너에서 폴더를 찾았다.
   - `restart a`: `a`만 다시 시작했고 `b`의 `StartedAt`은 그대로다.
   - `stop a`: `a`는 exited, `b`는 running이다.
   - `up b`: `Running`만 찍혔고 `a`는 exited 그대로다.
   - `up a`: `a`만 시작했다. 네 단계 내내 `b`의 `StartedAt`은 바뀌지 않았다.
   - **통과**
- 요청 밖 변경 없음: 확인 전과 후에 사용자 컨테이너 16개의 이름·상태·`StartedAt`을 비교했고 모두 같다. 상태를 바꾸는 orbctl 명령은 쓰지 않았다.
- 정리: `docker compose … down`을 했다. `docker ps -a --filter name=omcp-verify`의 결과는 0개이고 `omcp-verify` 네트워크도 0개다.

## 설계와 다른 곳 (VERIFY.md) — 받아들인다
1. `TestToolsList_Required`의 기대 표 줄을 Task 6이 아니라 각 도구를 등록한 Task 3·4·5 커밋에 넣었다. 등록만 하고 표에 넣지 않으면 그 커밋에서 테스트가 깨진다. 위에서 커밋마다 전체 확인이 통과하는 것을 확인했다. 최종 코드는 LLD와 같다.
2. Task 1·3~5에서 실패하는 테스트와 구현을 한 커밋으로 묶었다. WORK_ORDER 머리말이 허용하는 방식("commit red and green together and say so in VERIFY.md")이고, VERIFY.md에 적혀 있다.

## 메모 (반려 사유 아님)
- 실제 확인 3의 compose 파일에 `init: true`를 더했다. alpine의 `sleep`이 PID 1로 SIGTERM을 무시해 stop마다 10초를 기다리지 않게 하려는 것이다. 도구 동작과는 관계없다.
- `container_stop`은 docker의 10초 대기를 그대로 쓴다. 이 때문에 SIGTERM을 무시하는 컨테이너에서는 응답이 10초쯤 걸린다. 설계대로다(열린 질문 2).
- `CLAUDE.md`의 Key Design Decisions "Compose project discovery" 줄은 `working_dir`을 `compose_up`만 받는다고 적는다. `compose_service`도 이 인자를 받지만, 새 줄과 README 표가 이 내용을 담고 있어 개발을 잘못 이끌지는 않는다. 다음 문서 동기화 때 한 단어를 더하면 된다.
- `docs/HANDOFF.md`의 "도구 13개"는 지금 운영 바이너리 기준이라 맞다. 릴리스 때 배포팀이 고친다.

## 질문
없음.
