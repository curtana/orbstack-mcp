# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-12-02.md`).

## 지금 (2026-12-02)
- 버전과 운영 모두 v0.4.0이다(go-sdk v1.8.0).
  - 태그 `v0.4.0` = `main` c436003(PR #24). `develop`에 다시 합쳤다(PR #25, fd8bcb1).
  - 바뀐 것·확인·되돌리기는 `docs/releases/v0.4.0.md`에 있다.
- 운영 `~/.local/bin/orbstack-mcp`는 심볼릭 링크다(#27). 지금 `orbstack-mcp-0.4.0`을 가리킨다(`vcs.revision` c436003, `vcs.modified=false`).
  - 버전별 파일 `~/.local/bin/orbstack-mcp-X.Y.Z`를 두고, 한 번 만들면 고치지 않는다. 지금 운영 버전은 `readlink ~/.local/bin/orbstack-mcp`로 본다.
  - 교체와 되돌리기는 링크만 바꾼다: `ln -s orbstack-mcp-X.Y.Z ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`. 운영 경로를 `cp`나 `go build -o`로 덮어쓰지 않는다(`TEAMS.md` "배포").
  - 짧은 확인: `initialize` `2025-06-18`·`2025-11-25`와 `server/discover`(`2026-07-28`) 모두 도구 17개, `version` 0.4.0.
  - 되돌리기용으로 `~/.local/bin/orbstack-mcp-0.3.0`, `orbstack-mcp-0.2.0`, `orbstack-mcp-0.1.0`이 있다.
- v0.4.0에서 바뀐 것은 #8(PR #21)이다. go-sdk를 v1.3.1 → v1.8.0으로 올렸고 제품 코드는 그대로다(도구 17개).
  - 필수 키가 빠지거나 타입이 틀린 호출은 JSON-RPC -32602가 아니라 `IsError` 결과로 돌아온다(`CLAUDE.md` "Key Design Decisions").
  - 새 프로토콜 `2026-07-28`(`server/discover`)도 받는다. 자세한 것은 `docs/features/8-sdk-upgrade/`.
- 운영 방식: Claude Code(`~/.claude.json`)와 Claude 데스크톱이 운영 바이너리를 stdio로 띄운다. 바이너리를 바꾼 뒤에는 클라이언트에서 서버를 다시 연결한다(Claude Code `/mcp`, 데스크톱은 앱 재시작).
- 저장소는 `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`다. 모듈 경로가 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로라서 `go install …@latest`는 upstream 코드를 깐다. 빌드 방법은 README "Installation"에 있다.
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`를 따른다. PM은 대화 세션이고, 팀은 에이전트 `designer`·`developer`·`verifier`·`deployer`(`.claude/agents/`)로 부른다. 작업 로그는 `scripts/worklog.sh`(PM은 `logs/work/PM.log`), 릴리스 확인은 `scripts/release_check.sh`.

## 진행 중
- #27 운영 바이너리를 버전별 파일 + 심볼릭 링크로 관리. 운영 전환은 PM이 끝냈고, 문서 수정은 `feature/27-binary-symlink`에 있다.
- 운영 클라이언트에서 서버를 다시 연결해야 새 바이너리를 쓴다(Claude Code `/mcp`, 데스크톱은 앱 재시작). 다시 연결한 뒤 17개가 보이고 호출되는지 PM이 사용자와 확인한다(#8 SRS "받아들이는 조건").
- 릴리스 브랜치·워크트리 정리는 사용자 동의를 기다린다.
  - 브랜치: `feature/v0.4.0-docs`, `release/0.4.0`, `chore/main-into-develop-0.4.0`, `feature/v0.4.0-post-release`
  - 워크트리: `.claude/worktrees/` 아래 `v0.4.0-docs`·`release-0.4.0`·`main-into-develop-0.4.0`·`v0.4.0-build`(태그 분리 checkout)·`v0.4.0-post-release`
  - 마지막 기록은 `logs/work/v0.4.0/deployer.log`의 `DONE`이다.

## 다음 할 일
- 제어 기능 중 남은 후보(사용자와 정한 뒤 이슈로 만든다). #15에서는 범위 밖으로 두었다.
  - 컨테이너: kill·rm, 새 컨테이너 실행(`run`)
  - Compose: compose 파일 경로(`-f`)로 처음부터 올리기, 서비스 빌드·pull, `compose ps`, `compose_down`의 `working_dir`(#2 QUESTIONS 1에서 미룸)
  - 이미지·볼륨·네트워크 관리
  - 파괴적 도구의 MCP 어노테이션(`DestructiveHint`·`ReadOnlyHint` 등)
  - OrbStack: Linux 머신·Kubernetes 조작, `*.orb.local` 도메인. #15에서 뺀 것: `orbctl start`·`stop`·`restart`·`reset`·`delete`·`config` 변경.
- 메모(이슈로 만들지 않은 것):
  - 도구마다 오류를 `CallToolResult{IsError:true}`로 직접 싸는 래퍼가 있다(도구 17개 모두). SDK가 핸들러의 일반 error를 이미 `IsError`로 싸 주므로(go-sdk `mcp/server.go` AddTool) 걷어낼 수 있다. #8에서는 범위 밖으로 두었다(#8 QUESTIONS 2). 하려면 따로 이슈로 한다.
  - `restart_service` 설명("or all containers in a Compose service")이 실제 동작과 다르다. 실제로는 컨테이너 하나만 재시작한다.
  - `log_diff`의 `period2_end` 설명 예시 `now`를 `docker logs --until`이 받는지 확인하지 않았다.
  - 공백만 있는 값(`"   "`)은 빈 값 검사를 지나 docker까지 간다(#1 범위 밖).
  - `formatAllSection`은 받은 `inspectData`의 `Config.Env`를 덮어쓴다. 그 데이터를 다른 곳에서 다시 쓰면 `***`가 보인다(#3 검증 메모).
  - 출력 크기 제한이 없다. 라벨은 쉼표로 나눠 파싱한다(`list_containers`·`compose_logs`).

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`를 붙인다. upstream에는 올리지 않는다.
- 사용자 결정(설계 승인, QUESTIONS 답, 머지, 운영 반영)은 PM이 받아서 이슈 댓글과 PM 로그에 남긴다. QUESTIONS.md의 "답:"은 설계팀이 적는다.
- 개발팀은 실패 테스트만 커밋하면 빌드가 깨질 때 red와 green을 한 커밋으로 묶고, 그 사실을 VERIFY.md에 적어 왔다. 검증팀은 이를 받아들였다.
- `release_check.sh`에 걸리면 배포팀은 자기 문서에서 걸린 것만 고치고 기록한다. 코드나 다른 팀 파일에서 걸리면 `BLOCKED`로 멈춘다(v0.2.0 때 PM이 정함).
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖에 있다(RAG 것과 같은 내용을 복사해 둠). 없으면 `scripts/release_check.sh`가 실패한다. 문서에 홈 폴더 절대 경로를 쓰면 걸린다.
- 실제 Docker 확인은 일회용 컨테이너·프로젝트(`omcp-verify-…`, `--pull never`)로만 한다. 사용자의 컨테이너·Compose 프로젝트(`mcp`, `rag` 등)를 시험에 쓰지 않는다. `docker compose config`는 hook이 막는다(우회하지 않는다).
- `orbctl`은 상태를 보는 명령(`status`·`version`·`list`)만 부른다. `start`·`stop`·`restart`·`reset`·`delete`·`config` 변경은 실행하지 않는다.
- stdio로 직접 확인할 때는 stdin을 `sleep 1`로 잠깐 열어 둔다(`TEAMS.md` "짧은 실제 확인").
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/` · `docs/releases/` · `docs/features/` · `docs/handoff/` · go-sdk https://github.com/modelcontextprotocol/go-sdk (`docs/`, `docs/rough_edges.md`, `examples/`)
