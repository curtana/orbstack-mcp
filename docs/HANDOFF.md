# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 판은 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-12-24-5.md`. 이번에 줄이면서 뺀 자세한 내용이 거기 있다).

새 세션의 PM은 이 문서, `docs/process/TEAMS.md`, `logs/work/PM.log`의 끝 몇 줄, 열린 이슈(`gh issue list --repo curtana/orbstack-mcp`)를 먼저 본다.

## 지금 (2026-12-25)
- 운영은 **v0.10.1**이다(go-sdk v1.9.0, 도구 21개). 태그 `v0.10.1` = `main` 46733da, `develop`에도 합쳤다.
- 진행 중인 개발·릴리스, 열린 이슈·PR은 없다.
- 버전마다 바뀐 것·확인·되돌리기는 `docs/releases/`, 기능 설계와 결정은 `docs/features/`에 있다.
- 운영 `~/.local/bin/orbstack-mcp`는 버전별 파일 `orbstack-mcp-X.Y.Z`를 가리키는 심볼릭 링크다. 지금 버전은 `readlink ~/.local/bin/orbstack-mcp`로 본다.
  - 교체와 되돌리기는 링크만 바꾼다. 운영 경로를 `cp`나 `go build -o`로 덮어쓰지 않는다(절차는 `TEAMS.md` "배포").
  - 되돌리기용으로 `0.1.0`~`0.10.0` 파일이 남아 있다. 바로 앞 버전은 `0.10.0`이다.
- Claude Code와 Claude 데스크톱이 이 링크를 stdio로 띄우고, 세션마다 프로세스가 하나씩 뜬다.
  - 새 세션은 링크가 가리키는 버전으로 붙는다. 열려 있던 세션은 `/mcp` → `orbstack` → Reconnect를 해야 바뀐다. 앱을 끌 필요는 없다. 데스크톱 채팅만 앱을 다시 시작한다.
  - 2026-12-24에 PM 세션 하나가 v0.10.1로 다시 연결된 것을 확인했다. 먼저 열려 있던 다른 세션들은 그때 v0.9.0이었다. 해는 없다.
  - 실행 중인 서버의 버전은 `pgrep -f bin/orbstack-mcp`로 찾은 PID에 `lsof -a -p <PID> -d txt`를 써서 파일 이름으로 본다.
- 저장소는 `otsukatsuka/orbstack-mcp`의 포크다. 모듈 경로가 upstream 그대로라서 `go install …@latest`는 upstream 코드를 깐다. 빌드 방법은 README "Installation"에 있다.
- 기본 브랜치는 `develop`이고, 본 checkout은 `main`에 둔다.

## 사용자를 기다리는 것
- **브랜치·워크트리 정리(동의 필요)**: 이 판을 쓸 때 있던 `main`·`develop` 밖의 브랜치(로컬·원격)와 `.claude/worktrees/` 아래 워크트리는 모두 끝난 일의 것이다. 2026-12-25에 워크트리가 모두 깨끗하고 브랜치가 모두 `develop`에 들어간 것을 확인했다. 이 문서를 고친 `feature/handoff-2026-12-25`(워크트리 `handoff-1225`)도 머지되면 대상이다. 지우기 직전에 다시 확인하고, 그 뒤 새로 생긴 것은 건드리지 않는다.
- **`container_run` 마운트**: 쓰려면 사용자가 클라이언트 설정에 `ORBSTACK_MCP_MOUNT_ROOTS`(시험 전용 폴더)를 넣고 다시 연결한다(README "Mount roots for `container_run`"). 없으면 마운트 없는 실행만 된다. 에이전트는 실제 클라이언트 설정을 고치지 않는다.

## 다음 후보 (사용자와 정한 뒤 이슈로 만든다)
- 컨테이너: `kill`, `rm`
- Compose: `pull`, 빌드만 하는 도구와 `--no-cache`·`--pull`, `compose ps`, `compose_down`의 `working_dir`
- 이미지·볼륨·네트워크 관리(목록 보기는 #74로 끝남)
- 도구의 MCP 어노테이션(`DestructiveHint`·`ReadOnlyHint` 등)
- OrbStack: Linux 머신·Kubernetes 조작, `*.orb.local` 도메인, `orbctl start`·`stop`·`restart`·`reset`·`delete`·`config` 변경(#15에서 뺌)

## 알려진 문제와 한계 (이슈로 만들지 않음)
- `restart_service` 설명("or all containers in a Compose service")이 실제와 다르다. 컨테이너 하나만 재시작한다.
- `log_diff`의 `period2_end` 설명 예시 `now`를 `docker logs --until`이 받는지 확인하지 않았다.
- 공백만 있는 값은 빈 값 검사를 지나 docker까지 간다. `restart_service`·`container_start`·`container_stop`·`compose_service`에서 `-`로 시작하는 이름은 docker가 옵션으로 읽는다(셸 주입은 없다).
- `formatAllSection`은 받은 `inspectData`의 `Config.Env`를 덮어쓴다. 그 데이터를 다시 쓰면 `***`가 보인다.
- 라벨을 쉼표로 나눠 파싱한다(`list_containers`·`compose_logs`).
- 출력 크기 제한과 시간 제한은 `container_run`에만 있다.
- `container_run`의 stdout·stderr, compose 출력과 빌드 로그는 거르지 않는다(PM 결정, #37·#38·#50 QUESTIONS Q1). 명령이 찍은 env나 빌드 인자 값이 LLM으로 갈 수 있다.
- `container_run`의 시간 초과가 이미지 pull 도중이면 `docker kill`이 `No such container`로 실패하고, 그 사실을 오류에 적는다.
- compose `files`·`env`는 서버가 기억하지 않는다. up에는 매번 같은 값을 줘야 하고, 다른 `env`를 주면 컨테이너가 다시 만들어진다(#50).
- OrbStack 파일 공유: 호스트에서 파일을 키운 뒤 1초 안에 새 컨테이너로 읽으면 옛 길이에서 잘려 보일 때가 있다. 도구와 무관하다(#37 `reviews/code-1.md`).
- #78 수정(v0.10.1)은 Mock 단위 테스트로만 확인했고 실제 Docker로는 보지 않았다.
- 외부 검수: Codex 사용 한도는 2027-01-09 15:55까지다. 그 전에는 Claude sonnet이 대신한다. `claude` CLI 로그인이 만료돼 실패하면 사용자가 `claude auth login`을 한다.
- `scripts/codex-review.sh`는 gstack 2e0074a 기준이다. 더 새 판(0597f25)을 따라갈지는 정하지 않았다.
- `TEAMS.md` "짧은 실제 확인" 명령은 도구 수만 찍는다. 버전은 `id==1` 응답의 `serverInfo.version`으로 본다.

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`를 붙인다. upstream에는 올리지 않는다.
- 이슈 댓글에 외부 홍보 글이 붙을 수 있다(#37). 문서로 옮기지 않는다.
- PM이 정하는 것(사용자가 맡김): 설계 승인, 팀의 열린 질문, 검증 메모 반영, `develop` 머지. 결정은 QUESTIONS.md·이슈 댓글·PM 로그에 남긴다.
- 사용자에게 묻는 것: `main` 머지, 릴리스, 운영 반영, 범위 변경, 브랜치·워크트리 정리, 되돌릴 수 없는 일.
  - 릴리스는 사용자가 하자고 할 때만 한다. 작업을 마칠 때마다 권하지 않는다. 릴리스 승인은 머지·태그·운영 링크 교체까지로 받아 왔다.
- 실제 Docker 확인은 일회용 `omcp-verify-…`와 이미지 `alpine:3.20`(`--pull never`)으로만 하고 끝나면 지운다. 사용자의 컨테이너·Compose 프로젝트·이미지는 시험에 쓰지 않는다. `alpine:3.20`은 2026-12-24에 이 Mac에 없었다. 예외가 필요하면 먼저 PM에게 묻는다.
- `docker compose config`는 hook이 막는다. 우회하지 않는다.
- `orbctl`은 `status`·`version`·`list`만 부른다.
- `scripts/release_check.sh`는 git 밖의 `.git/info/personal-patterns`가 있어야 돈다. 문서에 홈 폴더 절대 경로나 비밀처럼 보이는 가짜 값(`TOKEN=` 뒤 12자 이상 등)을 쓰면 걸린다. 배포팀은 자기 문서만 고치고, 코드나 다른 팀 파일이면 `BLOCKED`로 멈춘다.
- 개발팀은 실패 테스트만 커밋하면 빌드가 깨질 때 red와 green을 한 커밋으로 묶고 VERIFY.md에 적는다.
- `logs/`와 빌드한 바이너리는 커밋하지 않는다.
