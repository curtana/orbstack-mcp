# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다.

## 지금 (2026-11-28)
- 버전 v0.2.0. 태그 `v0.2.0` = `main` 63604b1(PR #11), `develop`에도 합침(PR #12). 바뀐 것과 확인 결과는 `docs/releases/v0.2.0.md`.
- 운영 반영 끝: `~/.local/bin/orbstack-mcp`가 v0.2.0(짧은 확인: 도구 13개, `serverInfo.version` 0.2.0). 0.1.0 바이너리는 `~/.local/bin/orbstack-mcp.0.1.0`에 보관.
- 저장소: `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`. 모듈 경로는 upstream 것(`github.com/otsukatsuka/orbstack-mcp`) 그대로다.
- 운영: `~/.local/bin/orbstack-mcp` 바이너리 하나. Claude Code(`~/.claude.json`)와 Claude 데스크톱 설정이 이 경로를 stdio로 띄운다. 바꾼 뒤에는 클라이언트에서 서버를 다시 연결해야 한다.
- 도구 13개(`compose_up`·`compose_down`이 따로). README·`CLAUDE.md`도 13개로 맞췄다(v0.2.0 0단계).
- GitHub: Issues 켜짐, 기본 브랜치 `develop`. 본 checkout은 `main`에 둔다.
- 일하는 법: `docs/process/TEAMS.md`(PM·설계·개발·검증·배포, Git Flow, 릴리스 전 문서 동기화, 작업 로그 `scripts/worklog.sh`, 확인 `scripts/release_check.sh`).

## 진행 중
- 브랜치·워크트리 정리는 사용자 동의 대기: `feature/v0.2.0-docs`, `release/0.2.0`, `chore/main-into-develop-0.2.0`(원격 브랜치와 워크트리).

## 다음 할 일
- #8 MCP Go SDK 올리기(v1.3.1 → v1.8.0).
- 메모(이슈 아님):
  - 파괴적 도구에 MCP 어노테이션 없음.
  - `restart_service` 설명("or all containers in a Compose service")이 실제 동작(컨테이너 하나)과 다름.
  - `log_diff`의 `period2_end` 설명 예시 `now`가 `docker logs --until`에서 받아들여지는지 확인하지 않음.
  - 출력 크기 제한 없음. 라벨을 쉼표로 나눠 파싱함(`list_containers`·`compose_logs`).

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`. upstream에는 올리지 않는다.
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖이다(RAG 것과 같은 내용을 복사해 둠). 없으면 `scripts/release_check.sh`가 실패한다.
- 실제 Docker 확인은 일회용 컨테이너(`omcp-verify-…`)로만 한다. 사용자의 컨테이너·Compose 프로젝트를 시험에 쓰지 않는다.
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/` · `docs/features/` · `docs/handoff/`
