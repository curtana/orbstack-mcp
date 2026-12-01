# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-12-02.md`).

## 지금 (2026-12-02)
- 운영은 아직 v0.3.0이다(go-sdk v1.3.1).
  - 태그 `v0.3.0` = `main` 80f00a5(PR #18). `develop`에 다시 합쳤다(PR #19, 6b46b0b).
  - 바뀐 것·확인·되돌리기는 `docs/releases/v0.3.0.md`에 있다.
- 운영 바이너리 `~/.local/bin/orbstack-mcp`는 0.3.0이다. 짧은 확인 결과는 도구 17개, `serverInfo.version` 0.3.0이다.
  - 되돌리기용으로 0.2.0은 `~/.local/bin/orbstack-mcp.0.2.0`, 0.1.0은 `~/.local/bin/orbstack-mcp.0.1.0`에 있다.
- v0.3.0에서 바뀐 것은 #15(PR #16)다. 새 도구 `orbstack_status`·`container_start`·`container_stop`·`compose_service`가 들어와 13 → 17개가 됐다. `orbstack_status`는 `orbctl`을 부른다(`docker.NewOrbctlCLI`).
- `develop`에는 #8(PR #21)이 들어 있다. go-sdk를 v1.3.1 → v1.8.0으로 올렸고 제품 코드는 그대로다(도구 17개).
  - 필수 키가 빠지거나 타입이 틀린 호출은 JSON-RPC -32602가 아니라 `IsError` 결과로 돌아온다(`CLAUDE.md` "Key Design Decisions").
  - 새 프로토콜 `2026-07-28`(`server/discover`)도 받는다. 자세한 것은 `docs/features/8-sdk-upgrade/`.
- 운영 방식: Claude Code(`~/.claude.json`)와 Claude 데스크톱이 운영 바이너리를 stdio로 띄운다. 바이너리를 바꾼 뒤에는 클라이언트에서 서버를 다시 연결한다(Claude Code `/mcp`, 데스크톱은 앱 재시작).
- 저장소는 `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`다. 모듈 경로가 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로라서 `go install …@latest`는 upstream 코드를 깐다. 빌드 방법은 README "Installation"에 있다.
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`를 따른다. PM은 대화 세션이고, 팀은 에이전트 `designer`·`developer`·`verifier`·`deployer`(`.claude/agents/`)로 부른다. 작업 로그는 `scripts/worklog.sh`(PM은 `logs/work/PM.log`), 릴리스 확인은 `scripts/release_check.sh`.

## 진행 중
- **릴리스 v0.4.0.** 내용은 #8이다.
  - 0단계 문서 동기화는 `feature/v0.4.0-docs`이고, 이 HANDOFF가 그 결과다.
  - 그 다음은 `release/0.4.0` → `main` PR, 태그 `v0.4.0`, 운영 바이너리 교체다.
  - 진행 기록은 `logs/work/v0.4.0/deployer.log`에 있고, 결과는 `docs/releases/v0.4.0.md`에 적는다.
- v0.3.0 릴리스 브랜치·워크트리 정리는 사용자 동의를 기다린다.
  - 브랜치: `feature/v0.3.0-docs`, `release/0.3.0`, `chore/main-into-develop-0.3.0`, `feature/v0.3.0-post-release`
  - 워크트리: `.claude/worktrees/` 아래 `v0.3.0-docs`·`release-0.3.0`·`main-into-develop-0.3.0`·`v0.3.0-post-release`
  - 마지막 기록은 `logs/work/v0.3.0/deployer.log`의 `DONE`이다.

## 다음 할 일
- v0.4.0 운영 반영 뒤, 운영 클라이언트(Claude Code, Claude 데스크톱)에서 서버를 다시 연결해 17개가 보이고 호출되는지 PM이 사용자와 확인한다(#8 SRS "받아들이는 조건").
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
