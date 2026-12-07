# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-12-07-2.md`).

## 지금 (2026-12-07)
- 버전과 운영 모두 v0.5.0이다(go-sdk v1.9.0, 도구 17개).
  - 태그 `v0.5.0` = `main` 37bffbb(PR #34). `develop`에 다시 합쳤다(PR #35, 8452bff).
  - 바뀐 것·확인·되돌리기는 `docs/releases/v0.5.0.md`에 있다.
- v0.5.0에서 바뀐 것
  - #27(PR #28): 운영 바이너리를 버전별 파일과 링크로 관리(문서만).
  - #22(PR #30): 도구 17개의 `IsError` 래퍼를 걷어냈다. 핸들러 오류는 SDK가 `IsError` 결과로 감싼다. 동작은 그대로다(`CLAUDE.md` "tools/ package").
  - #31(PR #32): go-sdk v1.8.0 → v1.9.0. 제품 코드는 그대로다. 바깥에서 보이는 차이는 `initialize` 전에 온 요청의 오류 코드가 0에서 -32600으로 바뀐 것 하나다(`docs/features/31-sdk-v1.9.0/`).
- 운영 `~/.local/bin/orbstack-mcp`는 심볼릭 링크다(#27). 지금 `orbstack-mcp-0.5.0`을 가리킨다(`vcs.revision` 37bffbb, `vcs.modified=false`).
  - 짧은 확인: `initialize` `2025-06-18`·`2025-11-25`와 `server/discover`(`2026-07-28`) 모두 도구 17개, `version` 0.5.0.
  - 버전별 파일 `~/.local/bin/orbstack-mcp-X.Y.Z`를 두고, 한 번 만들면 고치지 않는다. 지금 운영 버전은 `readlink ~/.local/bin/orbstack-mcp`로 본다.
  - 새 버전은 이렇게 만든다: `test ! -e ~/.local/bin/orbstack-mcp-X.Y.Z && go build -o ~/.local/bin/orbstack-mcp-X.Y.Z .`. 만든 뒤 `vcs.revision`이 맞지 않으면 그 파일을 지우고 링크는 바꾸지 않는다.
  - 교체와 되돌리기는 링크만 바꾼다: `ln -s orbstack-mcp-X.Y.Z ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`.
  - 운영 경로를 `cp`나 `go build -o ~/.local/bin/orbstack-mcp`로 덮어쓰지 않는다. 링크를 따라가 지금 버전 파일을 덮어쓰고, 실행 중인 프로세스가 죽을 수 있다. README 설치 명령은 첫 설치용이다(`TEAMS.md` "배포").
  - 되돌리기용으로 `orbstack-mcp-0.4.0`, `orbstack-mcp-0.3.0`, `orbstack-mcp-0.2.0`, `orbstack-mcp-0.1.0`이 있다.
- 운영 방식: Claude Code(`~/.claude.json`)와 Claude 데스크톱이 링크 경로를 stdio로 띄운다. 세션마다 프로세스가 하나씩 뜬다. 바이너리를 바꾼 뒤에는 클라이언트에서 서버를 다시 연결한다. Code 탭이나 터미널에서는 `/mcp` → `orbstack` → Reconnect, 데스크톱 채팅은 앱을 다시 시작한다. 새 세션은 늘 링크가 가리키는 버전으로 붙는다.
- 저장소는 `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`다. 모듈 경로가 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로라서 `go install …@latest`는 upstream 코드를 깐다. 빌드 방법은 README "Installation"에 있다.
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`를 따른다. PM은 대화 세션이고, 팀은 에이전트 `designer`·`developer`·`verifier`·`deployer`(`.claude/agents/`)로 부른다. 작업 로그는 `scripts/worklog.sh`(PM은 `logs/work/PM.log`), 릴리스 확인은 `scripts/release_check.sh`.

## 진행 중
- v0.5.0 릴리스 브랜치·워크트리 정리는 사용자 동의를 기다린다.
  - 브랜치: `feature/v0.5.0-docs`, `release/0.5.0`, `chore/main-into-develop-0.5.0`, `feature/v0.5.0-post-release`
  - 워크트리: `.claude/worktrees/` 아래 `v0.5.0-docs`·`release-0.5.0`·`main-into-develop-0.5.0`·`v0.5.0-build`(분리 HEAD)·`v0.5.0-post-release`
  - 마지막 기록은 `logs/work/v0.5.0/deployer.log`의 `DONE`이다.

## 다음 할 일
- 사용자 클라이언트 재연결 확인: 운영 클라이언트(Claude Code, Claude 데스크톱)에서 서버를 다시 연결해 `serverInfo.version` 0.5.0, 도구 17개가 보이고 호출되는지 PM이 사용자와 확인한다.
- 제어 기능 중 남은 후보(사용자와 정한 뒤 이슈로 만든다). #15에서는 범위 밖으로 두었다.
  - 컨테이너: kill·rm, 새 컨테이너 실행(`run`)
  - Compose: compose 파일 경로(`-f`)로 처음부터 올리기, 서비스 빌드·pull, `compose ps`, `compose_down`의 `working_dir`(#2 QUESTIONS 1에서 미룸)
  - 이미지·볼륨·네트워크 관리
  - 파괴적 도구의 MCP 어노테이션(`DestructiveHint`·`ReadOnlyHint` 등)
  - OrbStack: Linux 머신·Kubernetes 조작, `*.orb.local` 도메인. #15에서 뺀 것: `orbctl start`·`stop`·`restart`·`reset`·`delete`·`config` 변경.
- 메모(이슈로 만들지 않은 것):
  - `restart_service`·`container_start`·`container_stop`·`compose_service`는 이름을 docker 인자 자리에 그대로 넣는다. 셸을 거치지 않아 주입은 없지만, `-`로 시작하는 값은 docker가 옵션으로 읽는다(`docs/releases/v0.3.0.md`).
  - `restart_service` 설명("or all containers in a Compose service")이 실제 동작과 다르다. 실제로는 컨테이너 하나만 재시작한다.
  - `log_diff`의 `period2_end` 설명 예시 `now`를 `docker logs --until`이 받는지 확인하지 않았다.
  - 공백만 있는 값(`"   "`)은 빈 값 검사를 지나 docker까지 간다(#1 범위 밖).
  - `formatAllSection`은 받은 `inspectData`의 `Config.Env`를 덮어쓴다. 그 데이터를 다른 곳에서 다시 쓰면 `***`가 보인다(#3 검증 메모).
  - 출력 크기 제한이 없다. 라벨은 쉼표로 나눠 파싱한다(`list_containers`·`compose_logs`).
  - TEAMS.md "짧은 실제 확인" 명령은 도구 수만 찍고 `serverInfo.version`은 찍지 않는다. 버전은 `id==1` 응답을 따로 본다(#27 검증 메모).
  - 오래된 세션의 `orbstack-mcp` 프로세스가 예전 바이너리로 남아 있을 수 있다. 해는 없고, Claude 앱을 완전히 종료하면 정리된다.

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`를 붙인다. upstream에는 올리지 않는다.
- 일상 판단은 PM이 정한다. 사용자가 맡겼다(2026-12-01). 설계팀 열린 질문, 설계 승인, 검증 메모 반영 같은 것이고, 추천안이나 더 나은 쪽을 골라 QUESTIONS.md·이슈 댓글·PM 로그에 남긴다.
  - 사용자에게 묻는 것: 머지, 릴리스, 운영 반영(링크 교체), 범위 변경, 브랜치·워크트리 정리, 되돌릴 수 없는 일.
  - "릴리즈해"는 v0.4.0 때 머지·태그·운영 반영까지 포함한 승인으로 받았다. v0.5.0 때는 "머지, 태그, 운영 링크 교체까지 릴리스를 시작할까요"라는 질문에 "Start release"로 답했다. 사용자는 v0.3.0 때 "바이너리 교체까지"를 골랐다.
- 개발팀은 실패 테스트만 커밋하면 빌드가 깨질 때 red와 green을 한 커밋으로 묶고, 그 사실을 VERIFY.md에 적어 왔다. 검증팀은 이를 받아들였다.
- `release_check.sh`에 걸리면 배포팀은 자기 문서에서 걸린 것만 고치고 기록한다. 코드나 다른 팀 파일에서 걸리면 `BLOCKED`로 멈춘다(v0.2.0 때 PM이 정함).
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖에 있다(RAG 것과 같은 내용을 복사해 둠). 없으면 `scripts/release_check.sh`가 실패한다. 문서에 홈 폴더 절대 경로를 쓰면 걸린다.
- 실제 Docker 확인은 일회용 컨테이너·프로젝트(`omcp-verify-…`)와 이미지 `alpine:3.20`(`--pull never`, compose는 `pull_policy: never`)으로만 한다. 사용자의 컨테이너·Compose 프로젝트(`service`, `rag` 등)와 그 이미지를 시험에 쓰지 않는다. `docker compose config`는 hook이 막는다(우회하지 않는다).
- `orbctl`은 상태를 보는 명령(`status`·`version`·`list`)만 부른다. `start`·`stop`·`restart`·`reset`·`delete`·`config` 변경은 실행하지 않는다.
- stdio로 직접 확인할 때는 stdin을 `sleep 1`로 잠깐 열어 둔다(`TEAMS.md` "짧은 실제 확인").
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/` · `docs/releases/` · `docs/features/` · `docs/handoff/` · go-sdk https://github.com/modelcontextprotocol/go-sdk (`docs/`, `docs/rough_edges.md`, `examples/`)
