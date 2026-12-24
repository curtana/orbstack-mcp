# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-12-24-4.md`).

새 세션의 PM은 이 문서, `docs/process/TEAMS.md`, `logs/work/PM.log`의 끝 몇 줄, 열린 이슈(`gh issue list --repo curtana/orbstack-mcp`)를 먼저 본다.

## 지금 (2026-12-24)
- 운영은 v0.10.1이다(go-sdk v1.9.0, 도구 21개).
  - 태그 `v0.10.1` = `main` 46733da(PR #82). `develop`에 다시 합쳤다(PR #83, c315912).
  - 바뀐 것·확인·되돌리기는 `docs/releases/v0.10.1.md`에 있다.
- v0.10.1에서 바뀐 것: #78(PR #81). `list_volumes`에서 같은 볼륨을 두 경로에 마운트한 컨테이너 이름이 두 번 나오던 것을 고쳤다. Mock 단위 테스트로만 확인했고 실제 Docker로는 보지 않았다.
- v0.10.0에서 바뀐 것
  - #74(PR #75): 읽기 전용 도구 `list_images`·`list_networks`·`list_volumes`(선택 인자 `name`). 자세한 것은 `docs/features/74-list-resources/`에 있다.
  - #72(PR #76): `scripts/codex-review.sh`를 gstack 원본 2e0074a로 맞춤. `CODEX_PARTS`로 이어 돌리면 고른 부분만 확인하고, 같은 결과 파일 뒤에 덧붙인다.
- 릴리스 PR을 연 뒤 `main` 머지 전에 검증팀이 `scripts/codex-review.sh`로 외부 검수를 한다(`TEAMS.md` "배포" 3단계). Codex가 한도면 Claude(기본 sonnet)가 대신한다.
- v0.8.0에서 바뀐 것: #50(PR #51). 자세한 것은 `docs/features/50-compose-files-env/`에 있다.
  - `compose_up`·`compose_down`·`compose_service`에 선택 인자 `files`(`-f`, 준 순서대로 `-p` 뒤에 넣음, 상대 경로는 작업 폴더 기준)와 `env`(이름 → 값, docker compose 프로세스 환경에 더함)가 생겼다.
  - `env` 이름이 빈 문자열이거나 `=`를 담으면 docker를 부르지 않고 오류다. 서버는 `env` 값을 결과에 싣지 않지만 compose 출력은 거르지 않는다(#50 QUESTIONS Q1, PM 결정).
  - `docker.Executor`에 `ExecCombinedEnv`(서버 환경 `os.Environ()` 위에 덧붙임)가 생겼다. 테스트는 같은 `On` 키, env는 `mock.Envs()`로 본다.
- v0.7.0의 `container_run`(#37)은 `docs/releases/v0.7.0.md`·`docs/features/37-container-run/`에 있다. 마운트는 서버 환경 변수 `ORBSTACK_MCP_MOUNT_ROOTS` 루트 아래만 된다(README "Mount roots for `container_run`").
- 운영 `~/.local/bin/orbstack-mcp`는 심볼릭 링크다(#27). 지금 `orbstack-mcp-0.10.1`을 가리킨다(`vcs.revision` 46733da, `vcs.modified=false`). 짧은 확인 결과는 `version` 0.10.1, 도구 21개다.
  - 버전별 파일 `~/.local/bin/orbstack-mcp-X.Y.Z`를 두고, 한 번 만들면 고치지 않는다. 지금 운영 버전은 `readlink ~/.local/bin/orbstack-mcp`로 본다.
  - 새 버전은 태그를 분리 워크트리로 checkout해 만든다: `test ! -e ~/.local/bin/orbstack-mcp-X.Y.Z && go build -o ~/.local/bin/orbstack-mcp-X.Y.Z .`. `go version -m`의 `vcs.revision`이 태그 커밋과 다르거나 `vcs.modified=true`면 그 파일을 지우고 링크는 바꾸지 않는다.
  - 교체와 되돌리기는 링크만 바꾼다: `ln -s orbstack-mcp-X.Y.Z ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`.
  - 운영 경로를 `cp`나 `go build -o ~/.local/bin/orbstack-mcp`로 덮어쓰지 않는다. 링크를 따라가 지금 버전 파일을 덮어쓰고, 실행 중인 프로세스가 죽을 수 있다. README 설치 명령은 첫 설치용이다(`TEAMS.md` "배포").
  - 되돌리기용으로 `orbstack-mcp-0.1.0`~`0.10.0`이 있다. 바로 앞 버전은 `orbstack-mcp-0.10.0`이다.
- 운영 방식: Claude Code(`~/.claude.json`)와 Claude 데스크톱이 링크 경로를 stdio로 띄운다. 세션마다 프로세스가 하나씩 뜬다. 바이너리를 바꾼 뒤에는 클라이언트에서 서버를 다시 연결한다. Code 탭이나 터미널에서는 `/mcp` → `orbstack` → Reconnect, 데스크톱 채팅은 앱을 완전히 다시 시작한다. 새 세션은 늘 링크가 가리키는 버전으로 붙는다.
- 저장소는 `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`다. 모듈 경로가 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로라서 `go install …@latest`는 upstream 코드를 깐다. 빌드 방법은 README "Installation"에 있다.
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`를 따른다. PM은 대화 세션이고, 팀은 에이전트 `designer`·`developer`·`verifier`·`deployer`(`.claude/agents/`)로 부른다. 작업 로그는 `scripts/worklog.sh`(PM은 `logs/work/PM.log`), 릴리스 확인은 `scripts/release_check.sh`.

## 진행 중
- 진행 중인 개발·릴리스는 없다. 릴리스 v0.10.1은 끝났다(기록 `logs/work/v0.10.1/deployer.log`).
- #78(`list_volumes`에 같은 컨테이너 이름이 두 번 나오던 것)은 v0.10.1로 운영에 반영했다.
- 다음 브랜치·워크트리 정리는 사용자 동의를 기다린다. 머지는 모두 끝났다.
  - v0.8.0과 #50
    - 브랜치(로컬·원격): `feature/50-compose-files-env`, `feature/v0.8.0-docs`, `release/0.8.0`, `chore/main-into-develop-0.8.0`, `feature/v0.8.0-post-release`
    - 워크트리: `.claude/worktrees/` 아래 `compose-files-env`·`v0.8.0-docs`·`release-0.8.0`·`main-into-develop-0.8.0`·`v0.8.0-build`(분리 HEAD)·`v0.8.0-post-release`
  - v0.8.0 뒤(#56·#58·#60·#62·#64·#65)
    - 브랜치(로컬·원격): `feature/56-codex-review`, `feature/58-codex-review-scan`, `feature/60-codex-review-parts`, `feature/62-codex-review-model`, `feature/64-release-prep`, `feature/65-release-rule`
    - 워크트리: `.claude/worktrees/` 아래 `codex-review`·`codex-review-2`·`codex-review-3`·`codex-review-4`·`release-prep-64`·`release-rule`
  - v0.9.0 릴리스
    - 브랜치(로컬·원격): `feature/v0.9.0-docs`, `release/0.9.0`, `chore/main-into-develop-0.9.0`, `feature/v0.9.0-post-release`
    - 워크트리: `.claude/worktrees/` 아래 `release-0.9.0-docs`·`release-0.9.0`·`main-into-develop-0.9.0`·`v0.9.0-build`(분리 HEAD)·`v0.9.0-post-release`
  - 2026-12-24 HANDOFF 갱신: 브랜치 `feature/handoff-2026-12-24`, 워크트리 `handoff-1224`
  - #74: 브랜치 `feature/74-list-resources`, 워크트리 `list-resources`
  - v0.10.0 릴리스
    - 브랜치(로컬·원격): `feature/v0.10.0-docs`, `release/0.10.0`, `chore/main-into-develop-0.10.0`, `feature/v0.10.0-post-release`
    - 워크트리: `.claude/worktrees/` 아래 `release-0.10.0-docs`·`release-0.10.0`·`main-into-develop-0.10.0`·`v0.10.0-build`(분리 HEAD)·`v0.10.0-post-release`
  - #78: 브랜치(로컬·원격) `feature/78-list-volumes-dup`, 워크트리 `volume-dup`
  - v0.10.1 릴리스
    - 브랜치(로컬·원격): `release/0.10.1`, `chore/main-into-develop-0.10.1`, `feature/v0.10.1-post-release`
    - 워크트리: `.claude/worktrees/` 아래 `release-0.10.1`·`main-into-develop-0.10.1`·`v0.10.1-build`(분리 HEAD)·`v0.10.1-post-release`
  - 정리할 때는 워크트리마다 깨끗한지, 브랜치마다 `develop`(또는 `main`)에 들어갔는지 먼저 본다.

## 다음 할 일
- 사용자 클라이언트 재연결 확인: 운영 클라이언트(Claude Code, Claude 데스크톱)에서 서버를 다시 연결해 `serverInfo.version` 0.10.1, 도구 21개가 보이는지 PM이 사용자와 확인한다.
- 사용자 설정: `container_run`의 마운트를 쓰려면 사용자가 클라이언트 설정에 `ORBSTACK_MCP_MOUNT_ROOTS`(시험 전용 폴더)를 넣고 서버를 다시 연결해야 한다(README "Mount roots for `container_run`"). 넣지 않으면 마운트 없는 실행만 된다. 에이전트는 실제 클라이언트 설정 파일을 고치지 않는다.
- 제어 기능 중 남은 후보(사용자와 정한 뒤 이슈로 만든다). 컨테이너 실행(`docker run --rm`)은 #37, compose 파일(`-f`)·환경 변수로 올리기는 #50으로 끝났다.
  - 컨테이너: `kill`, `rm`(#37 처음 제안에 있던 삭제, `--rm`이라 `container_run`에는 필요 없음)
  - Compose: `pull`, 빌드만 하는 도구·`--no-cache`·`--pull`(#38에서 범위 밖), `compose ps`, `compose_down`의 `working_dir`(#2 QUESTIONS 1에서 미룸)
  - 이미지·볼륨·네트워크 관리(목록 보기는 #74로 끝남)
  - 파괴적 도구의 MCP 어노테이션(`DestructiveHint`·`ReadOnlyHint` 등)
  - OrbStack: Linux 머신·Kubernetes 조작, `*.orb.local` 도메인. #15에서 뺀 것: `orbctl start`·`stop`·`restart`·`reset`·`delete`·`config` 변경.
- 메모(이슈로 만들지 않은 것)
  - 외부 검수에서 Codex를 대신 검수할 `claude` CLI는 로그인이 만료되면 실패한다(v0.9.0 1회차). 그때는 사용자가 `claude auth login`을 한다. Codex 사용 한도는 2027-01-09 15:55까지다(그 전 검수는 Claude sonnet이 대신).
  - gstack에 `codex-review.sh`의 더 새 판(0597f25, Windows·Linux 지원 등)이 있다. 지금 판은 2e0074a이고, 따라갈지는 정하지 않았다.
  - `container_run`의 결과에는 컨테이너 명령의 stdout·stderr가 스트림마다 16384바이트까지 그대로 담긴다. 명령이 env를 찍거나 마운트한 파일을 읽으면 그 내용이 LLM으로 간다. 거르지 않는다(#37 QUESTIONS Q1, PM 결정). 도구 자신의 머리말·오류에는 env 값을 싣지 않는다.
  - OrbStack 파일 공유: 호스트에서 파일을 그 자리에서 고쳐 크기를 키우고 1초 안에 새 컨테이너로 읽으면, 옛 길이에서 잘려 보일 때가 있다. 도구와 무관하고 `docker run`만 써도 재현된다. 1초쯤 기다리면 맞게 읽힌다(#37 `reviews/code-1.md` M1).
  - `container_run`의 시간 초과가 이미지 pull 도중에 걸리면 `docker kill`이 `No such container`로 실패하고 그 사실을 오류에 적는다(#37 `reviews/code-1.md` M2). 시험은 `pull: never`로 한다.
  - `files`·`env`는 서버가 기억하지 않고 `config_files` 라벨도 쓰지 않는다. up(`compose_up`, `compose_service` up)에는 같은 프로젝트에 같은 `files`·`env`를 줘야 한다. down·stop·restart는 파일 없이도 프로젝트 이름으로 동작한다(#50 HLD). up에 다른 `env`를 주면 컨테이너가 다시 만들어진다(#50 `reviews/code-1.md`).
  - `compose_up`·`compose_service`의 `build: true` 결과는 빌드 출력 전체라 길다. 빌드 로그에 Dockerfile 명령과 빌드 인자 값이 보일 수 있고, 거르지 않는다(#38 QUESTIONS Q1, PM 결정). `container_run`의 `timeout` 말고는 서버에 명령 시간 제한이 없다(#38 LLD §4).
  - `restart_service`·`container_start`·`container_stop`·`compose_service`는 이름을 docker 인자 자리에 그대로 넣는다. 셸을 거치지 않아 주입은 없지만, `-`로 시작하는 값은 docker가 옵션으로 읽는다(`docs/releases/v0.3.0.md`). `container_run`은 `-`로 시작하는 `image`를 거절한다.
  - `restart_service` 설명("or all containers in a Compose service")이 실제 동작과 다르다. 실제로는 컨테이너 하나만 재시작한다.
  - `log_diff`의 `period2_end` 설명 예시 `now`를 `docker logs --until`이 받는지 확인하지 않았다.
  - 공백만 있는 값(`"   "`)은 빈 값 검사를 지나 docker까지 간다(#1 범위 밖).
  - `formatAllSection`은 받은 `inspectData`의 `Config.Env`를 덮어쓴다. 그 데이터를 다른 곳에서 다시 쓰면 `***`가 보인다(#3 검증 메모).
  - `container_run` 말고는 출력 크기 제한이 없다. 라벨은 쉼표로 나눠 파싱한다(`list_containers`·`compose_logs`).
  - TEAMS.md "짧은 실제 확인" 명령은 도구 수만 찍고 `serverInfo.version`은 찍지 않는다. 버전은 `id==1` 응답을 따로 본다(#27 검증 메모).
  - 오래된 세션의 `orbstack-mcp` 프로세스가 예전 바이너리로 남아 있을 수 있다. 해는 없고, Claude 앱을 완전히 종료하면 정리된다.

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`를 붙인다. upstream에는 올리지 않는다.
- 이슈 댓글에 외부 홍보 글이 붙을 수 있다(#37). 문서로 옮기지 않는다.
- 일상 판단은 PM이 정한다. 사용자가 맡겼다(2026-12-01). 설계팀 열린 질문, 설계 승인, 검증 메모 반영 같은 것이고, 추천안이나 더 나은 쪽을 골라 QUESTIONS.md·이슈 댓글·PM 로그에 남긴다.
  - `develop` 머지도 PM이 판단한다(사용자 결정 2026-12-21).
  - 릴리스는 기능이 쌓였을 때 사용자가 하자고 하면 한다. 작업을 마칠 때마다 묻지 않는다(`TEAMS.md` "배포").
  - 사용자에게 묻는 것: `main` 머지, 릴리스, 운영 반영(링크 교체), 범위 변경, 브랜치·워크트리 정리, 되돌릴 수 없는 일.
  - 릴리스 승인은 머지·태그·운영 링크 교체까지로 받아 왔다: v0.4.0 "릴리즈해", v0.5.0 "Start release", v0.6.0·v0.7.0·v0.8.0 "네, 릴리스 시작", v0.9.0 "릴리즈하자", v0.10.0 "릴리스 시작해 주세요", v0.10.1 "릴리즈하고 운영반영해". v0.3.0 때는 "바이너리 교체까지"를 골랐다.
- 개발팀은 실패 테스트만 커밋하면 빌드가 깨질 때 red와 green을 한 커밋으로 묶고, 그 사실을 VERIFY.md에 적어 왔다. 검증팀은 이를 받아들였다.
- `release_check.sh`에 걸리면 배포팀은 자기 문서에서 걸린 것만 고치고 기록한다. 코드나 다른 팀 파일에서 걸리면 `BLOCKED`로 멈춘다(v0.2.0 때 PM이 정함).
  - 문서에 적는 시험용 가짜 값도 비밀 패턴(`TOKEN=` 뒤 12자 이상 등)에 걸린다. v0.7.0 때 #37 `WORK_ORDER.md`가 걸려 PR #46으로 고쳤다. 가짜 값은 상수 이름으로 적는다.
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖에 있다. 없으면 `scripts/release_check.sh`가 실패한다. 문서에 홈 폴더 절대 경로를 쓰면 걸린다.
- 실제 Docker 확인은 일회용 컨테이너·프로젝트(`omcp-verify-…`, `container_run`은 `name_prefix: omcp-verify-…`)와 이미지 `alpine:3.20`(`--pull never`, compose는 `pull_policy: never`)으로만 한다. 빌드를 시험하면 이미지 이름도 `omcp-verify-…`로 두고 끝나면 지운다(#38). 사용자의 컨테이너·Compose 프로젝트와 그 이미지를 시험에 쓰지 않는다. `docker compose config`는 hook이 막는다(우회하지 않는다).
- `orbctl`은 상태를 보는 명령(`status`·`version`·`list`)만 부른다. `start`·`stop`·`restart`·`reset`·`delete`·`config` 변경은 실행하지 않는다.
- stdio로 직접 확인할 때는 stdin을 `sleep 1`로 잠깐 열어 둔다(`TEAMS.md` "짧은 실제 확인").
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/` · `docs/releases/` · `docs/features/` · `docs/handoff/` · go-sdk https://github.com/modelcontextprotocol/go-sdk (`docs/`, `docs/rough_edges.md`, `examples/`)
