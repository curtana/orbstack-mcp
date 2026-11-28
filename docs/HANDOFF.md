# HANDOFF

이어받는 데 꼭 필요한 것만 둔다. 지난 HANDOFF는 날짜를 붙여 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 남긴다.

## 지금 (2026-11-28)
- 버전 0.1.0(`main.go`), 태그 없음. 저장소는 `otsukatsuka/orbstack-mcp`의 포크 `curtana/orbstack-mcp`이고, upstream 커밋 그대로다(0e71fb8).
- 운영: `~/.local/bin/orbstack-mcp` 바이너리 하나. Claude Code(`~/.claude.json`)와 Claude 데스크톱 설정이 이 경로를 stdio로 띄운다. 바꾼 뒤에는 클라이언트에서 서버를 다시 연결해야 한다.
- 도구 13개(`compose_up`·`compose_down`이 따로). README와 `CLAUDE.md`는 "12개"라고 쓴다. 첫 릴리스 0단계에서 맞춘다.
- 일하는 법: `docs/process/TEAMS.md`(PM·설계·개발·검증·배포, Git Flow, 릴리스 전 문서 동기화, 작업 로그 `scripts/worklog.sh`, 확인 `scripts/release_check.sh`).

## 진행 중
- 없음.

## 다음 할 일
- 사용자: GitHub에서 이 포크의 Issues를 켜고, `develop` 브랜치를 만들어 기본 브랜치로 둔다(TEAMS.md "브랜치와 GitHub").
- 첫 이슈 후보(2026-11-28 코드 분석):
  - 스키마 필수 필드가 설명과 다름: `container_stats.container`, `container_inspect.section`이 필수로 나온다(`omitempty` 없음). 반대로 `restart_service`·`container_exec`·`log_diff`는 빈 값을 검사하지 않는다.
  - `compose_down` 뒤 `compose_up`이 항상 실패한다. 작업 폴더를 남은 컨테이너 라벨에서만 찾기 때문이다(`tools/compose_up_down.go` `discoverWorkDir`).
  - `container_inspect`의 `env`·`all`이 환경 변수 값을 그대로 LLM에 보낸다. 어떻게 다룰지는 사용자가 정한다.
  - `gofmt` 위반 2개(`tools/container_events.go`, `tools/list_containers.go`). 전체 확인 명령의 `gofmt` 단계가 지금은 실패한다. 작은 일이라 설계 문서 없이 진행한다.
  - 메모: 파괴적 도구에 MCP 어노테이션 없음, `restart_service` 설명이 실제 동작(컨테이너 하나)과 다름, 출력 크기 제한 없음, 라벨을 쉼표로 나눠 파싱.

## 주의
- `gh issue`·`gh pr`에는 늘 `--repo curtana/orbstack-mcp`. upstream에는 올리지 않는다.
- 개인 표지 목록 `.git/info/personal-patterns`는 git 밖이다(RAG 것과 같은 내용을 복사해 둠). 없으면 `scripts/release_check.sh`가 실패한다.
- 실제 Docker 확인은 일회용 컨테이너(`omcp-verify-…`)로만 한다. 사용자의 컨테이너·Compose 프로젝트를 시험에 쓰지 않는다.
- `logs/`와 빌드한 `orbstack-mcp` 바이너리는 커밋하지 않는다.

보기: `README.md` · `CLAUDE.md` · `docs/process/TEAMS.md` · `.claude/agents/`
