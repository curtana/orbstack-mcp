# #27 코드(문서) 검증 1회차

- 판정: **통과**
- 검증한 커밋: `8dff503` (`feature/27-binary-symlink`)
- 날짜: 2026-12-02
- 작업지시: 이슈 #27 본문(설계 문서 없음), PM 결정 2건(README 설치 절은 그대로 둔다, 과거 기록은 고치지 않는다)
- 검증 장소: 분리 워크트리 `verify-27-1`(검증 뒤 삭제), 절차 시험은 임시 폴더(검증 뒤 삭제). `~/.local/bin`은 읽기만 했다.

## 확인 결과

| # | 항목 | 결과 |
|---|---|---|
| 1 | 전체 확인 `test -z "$(gofmt -l .)" && go vet ./... && go test ./...` | 통과 (exit 0). `verify/27_check.sh`는 없다. 문서만 바꾼 이슈라 필요 없다 |
| 2 | 절차가 이슈 본문과 맞는가 | 맞다. 빌드는 `go build -o ~/.local/bin/orbstack-mcp-X.Y.Z .`, 링크는 `ln -s orbstack-mcp-X.Y.Z ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`(임시 링크를 만든 뒤 `mv -f`로 옮긴다), 확인은 `readlink`. 되돌리기도 같은 명령으로 링크만 바꾼다. `go version -m`으로 `vcs.revision`·`vcs.modified=false`를 확인하는 단계가 TEAMS.md 3-3과 deployer.md에 있다 |
| 3 | 버전 파일을 덮어쓰지 않는가 | TEAMS.md 3-2와 deployer.md에 "같은 이름 파일이 이미 있으면 멈춘다"가 있다. 다만 명령 자체는 멈추지 않는다(메모 1) |
| 4 | 임시 폴더에서 따라 하기 | 가짜 파일 `orbstack-mcp-0.3.0`·`orbstack-mcp-0.4.0`과 링크를 만들고 문서 명령을 그대로 실행했다. 교체 뒤 `readlink`는 `orbstack-mcp-0.4.0`, 실행 결과는 새 파일. 되돌린 뒤에는 `orbstack-mcp-0.3.0`, 이전 파일. 버전 파일의 내용과 inode는 바뀌지 않았다 |
| 5 | 경로가 비는 순간 | 교체·되돌리기를 600번 하는 동안 다른 프로세스가 `test -e`로 417,805번 확인했다. 경로가 없던 순간은 0번이다. `mv -f`는 rename(2)로 링크 자체를 바꾼다 |
| 6 | 임시 링크가 남아 있을 때 | `ln -s`가 `File exists`로 실패하고 `&&` 때문에 `mv`는 실행되지 않는다. 운영 링크는 바뀌지 않는다 |
| 7 | 운영 상태(읽기만) | `readlink ~/.local/bin/orbstack-mcp` = `orbstack-mcp-0.4.0`. 보관본은 `orbstack-mcp-0.1.0`·`0.2.0`·`0.3.0`. `.orbstack-mcp.tmp`는 남아 있지 않다. `orbstack-mcp-0.4.0`의 `vcs.revision`은 `c436003c…`이고 태그 `v0.4.0`과 같다. `vcs.modified=false`. 짧은 실제 확인: 도구 17개, `serverInfo.version` 0.4.0 |
| 8 | 남은 덮어쓰기 절차 | 과거 기록과 README를 빼고 grep을 돌렸다. `docs/releases/v0.4.0.md`의 80·84·95·100·122행만 나온다. 모두 v0.4.0 본문의 과거 기록이고(PM 결정), 되돌리기 절 아래에 #27 메모가 붙어 있다. 그 밖에는 남은 것이 없다 |
| 9 | 문서끼리 맞는가 | TEAMS.md, deployer.md, HANDOFF가 같은 명령을 쓴다. 이름도 같다: `orbstack-mcp-X.Y.Z`, `.orbstack-mcp.tmp`, `readlink`. deployer.md는 "TEAMS.md '배포' 3단계 '운영 반영'"을 가리키고, 그 내용과 같다 |
| 10 | deployer.md 4단계 한 줄(범위 밖 수정) | 받아들인다. "되돌리는 방법(이전 태그와 명령)" → "(이전 버전과 링크를 바꾸는 명령)". TEAMS.md 4단계가 바뀐 내용과 맞추는 수정이다. 고치지 않았다면 deployer.md와 TEAMS.md가 서로 어긋났을 것이다 |
| 11 | 비밀·개인정보 | 바뀐 줄에 홈 절대 경로(`/Users/…`), 토큰, 키, 메일 주소가 없다. 경로는 모두 `~`를 쓴다 |

## 메모 (반려 사유 아님)

1. **"같은 이름 파일이 있으면 멈춘다"는 사람이 지켜야 하는 규칙이다.** `go build -o`는 이미 있는 Go 바이너리를 오류 없이(rc=0) **같은 inode에 덮어쓴다.** 임시 폴더에서 재현했다. 실행 중인 버전 파일을 다시 빌드하면 이슈가 막으려던 문제가 그대로 생긴다. 다음처럼 확인을 명령에 붙이면 저절로 멈춘다.
   `test ! -e ~/.local/bin/orbstack-mcp-X.Y.Z && go build -o ~/.local/bin/orbstack-mcp-X.Y.Z .`
2. **README 설치 절**(`go build -o ~/.local/bin/orbstack-mcp .`)은 PM 결정대로 두었다. 다만 이미 링크로 설치한 곳에서 이 명령을 실행하면 문제가 생긴다. 링크를 따라가 **지금 운영 버전 파일(예: `orbstack-mcp-0.4.0`)을 같은 inode로 덮어쓴다.** 임시 폴더에서 재현했다. 처음 설치 안내라는 말을 한 줄 붙일지 PM이 판단하면 된다.
3. `CLAUDE.md`의 "Production is the binary at `~/.local/bin/orbstack-mcp`"는 틀린 말은 아니다. 다만 이제 링크이니 다음 문서 동기화 때 "symlink to the versioned binary"로 맞추면 좋다.
4. TEAMS.md "짧은 실제 확인" 명령은 도구 수와 이름만 출력하고 `serverInfo.version`은 출력하지 않는다. 받아들이는 조건의 "0.4.0"은 `id==1` 응답을 따로 봐서 확인했다.
5. 버전 파일을 바로 `~/.local/bin`에 빌드한 뒤 `vcs.revision`을 확인한다. 그래서 값이 틀리면 잘못된 버전 파일이 남는다. 이때는 링크를 바꾸지 않고 그 파일을 지우면 된다. 이 내용을 문서에 한 줄 적어 둘 수 있다.
