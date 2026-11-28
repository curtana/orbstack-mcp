# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다(바로 앞 판: `HANDOFF-2026-11-28.md`).

## 지금 (2026-11-28)
- 버전 v0.2.0, 운영도 v0.2.0. 태그 `v0.2.0` = `main` 63604b1(PR #11), `develop`에 다시 합침(PR #12). 바뀐 것·확인·되돌리기: `docs/releases/v0.2.0.md`.
- 운영: `~/.local/bin/orbstack-mcp` 바이너리 하나(짧은 확인: 도구 13개, `serverInfo.version` 0.2.0). Claude Code(`~/.claude.json`)와 Claude 데스크톱이 이 경로를 stdio로 띄운다. 바꾼 뒤에는 클라이언트에서 서버를 다시 연결한다(Claude Code `/mcp`, 데스크톱은 앱 재시작). 되돌리기용 0.1.0은 `~/.local/bin/orbstack-mcp.0.1.0`.
- v0.2.0에서 바뀐 것: 스키마 필수 필드를 설명과 맞춤·빈 값 검사(#1), `compose_up.working_dir`로 내린 프로젝트 다시 올리기(#2), `container_inspect`가 환경 변수 값을 기본으로 `KEY=***`로 가림·`show_env_values`로 켬(#3), gofmt(#4).
- 저장소: `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`. 모듈 경로는 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로라 `go install …@latest`는 upstream 코드를 깐다. 빌드는 README "Installation".
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 원격 브랜치는 `main`·`develop`뿐, 워크트리 없음. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`. PM은 대화 세션이고, 팀은 에이전트 `designer`·`developer`·`verifier`·`deployer`(`.claude/agents/`)로 부른다. 작업 로그 `scripts/worklog.sh`(PM은 `logs/work/PM.log`), 릴리스 확인 `scripts/release_check.sh`.

## 진행 중
- 없음. 마지막 기록: `logs/work/PM.log`의 `#v0.2.0 DONE`.

## 다음 할 일
- **제어 기능 재검토(사용자가 정한 다음 일).** 지금 도구는 13개 중 9개가 조회·진단이고 바꾸는 도구는 `container_exec`·`restart_service`·`compose_up`·`compose_down`뿐이다(원래 디버깅용). 사용자와 함께 무엇을 넣을지 정한 뒤 이슈로 하나씩 만든다. 후보:
  - 컨테이너 단위: start·stop·kill·rm, 새 컨테이너 실행(`run`)
  - Compose: compose 파일 경로(`-f`)로 처음부터 올리기, 서비스 하나만 재시작·빌드·pull, `compose ps`, `compose_down`의 `working_dir`(#2 QUESTIONS 1에서 미룸)
  - 이미지·볼륨·네트워크 관리
  - 파괴적 도구의 MCP 어노테이션(`DestructiveHint`·`ReadOnlyHint` 등)
  - OrbStack 전용(`orb`/`orbctl` Linux 머신·Kubernetes, `*.orb.local` 도메인). 지금은 평범한 `docker` CLI만 부른다.
- **#8 MCP Go SDK 올리기(v1.3.1 → v1.8.0).** 제어 기능 앞에 하거나 함께 한다. 주의할 변화는 이슈 본문에 있다. 특히 v1.5.0부터 입력 검증 실패가 JSON-RPC -32602가 아니라 `IsError` 결과가 되므로 #1의 결정(QUESTIONS 1 (가))과 `tools/schema_test.go`를 다시 본다.
- 메모(이슈 아님):
  - 도구마다 오류를 `CallToolResult{IsError:true}`로 직접 싸는 13줄 래퍼가 있다. SDK가 핸들러의 일반 error를 이미 `IsError`로 싸 주므로(go-sdk `mcp/server.go` AddTool) 걷어낼 수 있다. #8 때 같이 보기 좋다.
  - `restart_service` 설명("or all containers in a Compose service")이 실제 동작(컨테이너 하나)과 다르다.
  - `log_diff`의 `period2_end` 설명 예시 `now`를 `docker logs --until`이 받는지 확인하지 않았다.
  - 공백만 있는 값(`"   "`)은 빈 값 검사를 지나 docker까지 간다(#1 범위 밖).
  - `formatAllSection`은 받은 `inspectData`의 `Config.Env`를 덮어쓴다. 그 데이터를 다른 데서 다시 쓰면 `***`가 보인다(#3 검증 메모).
  - 출력 크기 제한 없음. 라벨을 쉼표로 나눠 파싱함(`list_containers`·`compose_logs`).

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`. upstream에는 올리지 않는다.
- 사용자 결정(설계 승인, QUESTIONS 답, 머지, 운영 반영)은 PM이 받아 이슈 댓글과 PM 로그에 남기고, QUESTIONS.md의 "답:"은 설계팀이 적는다.
- 지금까지 개발팀은 실패 테스트만 커밋하면 빌드가 깨질 때 red와 green을 한 커밋으로 묶고 VERIFY.md에 적었다. 검증팀은 이를 받아들였다.
- 배포팀은 `release_check.sh`가 자기 문서에서 걸린 것만 고치고 적는다. 코드나 다른 팀 파일에서 걸리면 `BLOCKED`로 멈춘다(v0.2.0 때 PM 판단).
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖이다(RAG 것과 같은 내용을 복사해 둠). 없으면 `scripts/release_check.sh`가 실패한다. 문서에 홈 폴더 절대 경로를 쓰면 걸린다.
- 실제 Docker 확인은 일회용 컨테이너·프로젝트(`omcp-verify-…`, 로컬 이미지 `--pull never`)로만 한다. 사용자의 컨테이너·Compose 프로젝트(`mcp`, `rag` 등)를 시험에 쓰지 않는다. `docker compose config`는 hook이 막는다(우회하지 않는다).
- stdio로 직접 확인할 때는 stdin을 `sleep 1`로 잠깐 열어 둔다(`TEAMS.md` "짧은 실제 확인").
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/` · `docs/releases/v0.2.0.md` · `docs/features/` · `docs/handoff/` · go-sdk https://github.com/modelcontextprotocol/go-sdk (`docs/`, `docs/rough_edges.md`, `examples/`)
