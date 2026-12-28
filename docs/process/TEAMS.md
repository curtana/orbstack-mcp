# 팀 운영 방식

기능 하나를 PM · 설계팀 · 개발팀 · 검증팀 · 배포팀이 나눠 맡는다. PM은 사용자와 대화하는 세션이고, 나머지는 `.claude/agents/`에 정의한 에이전트다.

| 팀 | 에이전트 | 하는 일 | 하지 않는 일 |
|---|---|---|---|
| PM | (대화 세션) | 이슈·마일스톤·우선순위, 팀 호출, 질문 전달, 3회 반복 조율, 배포 호출, 사용자 보고 | 설계·코딩을 직접 하지 않는다 |
| 설계팀 | `designer` | SRS, HLD, LLD, 작업지시서(영문) 작성, 개발팀 질문에 답 | 제품 코드를 쓰지 않는다 |
| 개발팀 | `developer` | HLD·LLD·작업지시서대로 코딩(TDD), 검증 함수와 확인 조건 제공 | 설계를 혼자 바꾸지 않는다 (설계팀에 문의) |
| 검증팀 | `verifier` | 설계 문서 검수, 코드 검증, 결과 보고 | 설계 문서·코드를 **직접 고치지 않는다** |
| 배포팀 | `deployer` | 개인정보·보안 확인, 무결성 검증, release·태그, Release 문서, HANDOFF | PM 말고는 아무도 호출하지 않는다 |

## 원칙 (모든 팀)

orbstack-mcp는 한 사람이 이 Mac의 OrbStack을 AI 클라이언트(Claude Code·Claude 데스크톱)로 다루려고 쓰는 작은 MCP 서버다. 적은 자원을 요청한 기능에만 쓴다.
- **요청한 기능만 만든다.** 차단, 필터, 사전 확인, 재시도, 캐시, 보호 장치를 덧붙이지 않는다. 실패할 docker 명령은 실패하게 두고 그 오류를 그대로 돌려준다.
- **검사는 기능보다 작게 한다.** `docker.Mock`을 쓰는 단위 테스트와 짧은 실제 확인이면 된다. 시험용 Docker 스택이나 별도 검사 장치를 만들지 않는다.
- **도구 출력은 LLM이 읽는다.** 출력에 담긴 것은 모두 AI 클라이언트(와 그 제공사)로 간다.
- **반려 기준.** 반려는 다음 넷 중 하나일 때만 한다. 그 밖은 한 줄 메모로 남긴다.
  - 요청한 기능이 동작하지 않는다.
  - 도구가 요청한 것 밖의 컨테이너·볼륨·호스트를 바꾼다(지우기·멈추기·재시작·명령 실행).
  - 비밀이나 개인정보가 샌다(코드·문서·커밋, 또는 도구 출력에 의도하지 않게).
  - 문서끼리 어긋나 개발을 잘못 이끈다.

## 흐름

```
사용자 요청 → PM: 이슈 · feature 워크트리
  → 설계팀: SRS · HLD · LLD · WORK_ORDER(영문)
  → PM: push · develop으로 초안 PR(Closes #이슈)
  → 검증팀: 설계 검수 ──(반려)──→ 설계팀
  → 사용자 승인
  → 개발팀: 코딩 · 검증 함수 · VERIFY.md ──(질문)──→ 설계팀
  → 검증팀: 별도 워크트리에서 검증 후 삭제 ──(반려)──→ 개발팀
  → PM: PR을 머지 준비로 바꿈 · 판단해서 develop에 머지 (여기까지가 작업 완료)
  → (사용자가 릴리스하자고 할 때) PM → 배포팀: 문서 동기화(코드 기준) → 개인정보·보안 확인 → 무결성 검증 → release PR → (검증팀) 외부 검수 → 머지 · 태그 → 운영 바이너리 교체 → Release 문서 · HANDOFF
```

단계마다(설계 통과, 개발 끝, 검증 결과) PM이 이슈에 한국어 댓글로 진행과 결정을 남기고, 새 커밋은 바로 push한다. 자세한 규칙은 아래 "브랜치와 GitHub".

- 설계팀 · 개발팀 · 검증팀은 서로 직접 요청할 수 있다. **배포팀은 PM만 호출한다.**
- 에이전트는 다른 에이전트를 띄우거나 답을 기다릴 수 없다. 그래서 요청은 이렇게 한다.
  1. 요청하는 팀이 `QUESTIONS.md`에 적는다. 검증팀은 보고서에 적는다.
  2. 로그에 `ASK`를 남기고, 할 수 있는 데까지 한 뒤 끝낸다. 마지막 응답에 질문과 받을 팀을 적는다.
  3. PM이 상대 팀을 불러 요청을 **그대로** 전한다. PM은 이때 내용을 판단하지 않는다.
  4. 답이 오면 PM이 원래 팀을 다시 부른다. 그 팀은 로그를 보고 이어서 한다.
- **코드와 문서는 같은 PR로 머지한다.** 코드가 바꾸는 문서(README의 도구 목록·인자·설치법, `CLAUDE.md`, 기능 문서)를 함께 고친다. 문서가 빠진 기능 PR은 머지할 준비가 안 된 것이다.
- **같은 문제가 3번째 나오면** (같은 반려 사유, 같은 질문, 같은 실패) 그 팀은 멈추고 PM에게 넘긴다. PM이 조율하고, 필요하면 사용자에게 묻는다.

## 언어

사용자 결정 2026-12-28(RAG PM이 전함. 사용자의 말은 GStack `personal/TEAM-METHOD.md` 3-2절에 있다).

| 글 | 언어 |
|---|---|
| 세션·에이전트 사이의 일(팀을 부르는 요청, 메시지, 마지막 응답의 보고) | 영어 |
| 사용자가 읽는 것(요청, 승인·결정 질문, 보고, 이슈·PR 글) | **반드시 한국어.** 짧고 쉽게, 결론부터 |
| 문서 | 한국어가 기본. 사용자가 영문을 요청한 것만 영어 |
| 작업지시서(`WORK_ORDER.md`) | **반드시 영어**(사용자가 요청함) |

- 팀이 저장소에 남기는 글(`QUESTIONS.md`, `VERIFY.md`, `reviews/*.md`)은 문서다. 한국어로 쓴다.
- PM은 영어로 받은 보고를 사용자에게 한국어로 전한다.
- 사용자의 말은 영어 글에서도 원문 그대로 옮긴다.
- 이미 있는 문서는 이 규칙 때문에 다시 쓰지 않는다.

## 브랜치와 GitHub

모든 일은 GitHub(`curtana/orbstack-mcp`)의 이슈·PR·워크트리로 한다. 브랜치는 Git Flow를 기본으로 삼는다.

이 저장소는 `otsukatsuka/orbstack-mcp`의 **포크**다. `gh`는 포크에서 기본으로 부모 저장소를 고를 수 있으므로, `gh issue`·`gh pr` 명령에는 늘 `--repo curtana/orbstack-mcp`를 붙인다. upstream에는 PR·이슈를 내지 않는다(사용자가 따로 정할 때만).

| 브랜치 | 만드는 곳 | 합치는 곳 | 쓰임 |
|---|---|---|---|
| `main` | — | — | 운영 전용. release·hotfix만 받고 버전 태그 `vX.Y.Z`를 붙인다 |
| `develop` | — | — | 통합 브랜치, GitHub 기본 브랜치. `Closes #n`은 여기에 머지될 때 이슈를 닫는다 |
| `feature/<이슈>-<이름>` | `develop` | `develop`으로 PR | 이슈 하나에 브랜치 하나 |
| `release/X.Y.Z` | `develop` | `main`으로 PR → 태그 → `main`을 `develop`에 다시 합침 | 릴리스 |
| `hotfix/X.Y.Z` | `main` | `main`으로 PR → 태그 → `develop`에도 합침 | 운영 긴급 수정 |

- **이슈에서 시작한다.** 일을 시작하기 전에 이슈를 만들거나 찾는다.
- **워크트리에서 일한다.** 본 checkout에서 브랜치를 바꾸지 않는다.
  `git fetch origin && git worktree add .claude/worktrees/<이름> -b feature/<이슈>-<이름> origin/develop`
- **일찍 올린다.** 커밋이 생기면 바로 push하고, `develop`으로 초안 PR(`Closes #이슈`)을 연다. 로컬 워크트리에만 두지 않는다.
- **이슈에 남긴다.** 설계 통과, 개발 끝, 검증 결과, 사용자 결정이 나올 때마다 이슈에 한국어 댓글을 단다.
- **초안을 푸는 때.** 코드 검증을 통과하면 PR을 머지 준비로 바꾸고, PM이 판단해 `develop`에 머지한다(사용자 결정 2026-12-21). `main` 머지는 사용자 승인이 있어야 한다.
- **머지한 뒤.** 원격 브랜치와 워크트리는 사용자가 동의하면 지운다.
- 브랜치 보호 규칙은 없다. 규칙은 이 문서로 지킨다.

## 문서

진행 중에 생기는 **모든 문서**(작업지시서 포함)는 `docs/` 아래에 두고 git으로 관리한다.

```
docs/
  HANDOFF.md                  지금 이어받는 데 필요한 최소한 (배포팀)
  handoff/HANDOFF-<날짜>.md    HANDOFF에서 빠진 지난 내용
  process/TEAMS.md            이 문서
  features/<이슈>-<이름>/      기능별 문서 (아래 표)
    reviews/                  검증팀 보고서: design-<회차>.md, code-<회차>.md
  releases/vX.Y.Z.md          Release 문서 (배포팀)
```

작업 로그(`logs/work/`)는 문서가 아니라 기록이다. 그래서 git 밖, 본 checkout에 둔다(아래 "작업 로그").

기능 문서는 `docs/features/<이슈>-<이름>/`에 둔다.

| 파일 | 쓰는 팀 | 언어 | 내용 |
|---|---|---|---|
| `SRS.md` | 설계 | 한국어 | 요구사항: 목적, 기능·비기능 요구, 범위 밖, 받아들이는 조건 |
| `HLD.md` | 설계 | 한국어 | 상위 설계: 구성 요소(`tools/`·`docker/`), 도구 경계, 데이터 흐름, 선택한 방식과 버린 방식 |
| `LLD.md` | 설계 | 한국어 | 상세 설계: 파일, 함수 시그니처, args 구조체와 `jsonschema` 태그, 실행할 docker 인자, 오류 처리 |
| `WORK_ORDER.md` | 설계 | **영어** | 작업지시서: 작업 순서, 작업마다 바꿀 파일·테스트·완료 조건 |
| `QUESTIONS.md` | 설계 · 개발 | 한국어 | 팀 사이 질문과 답 (누가 · 언제 · 답). 검증팀의 질문은 보고서에 적는다 |
| `VERIFY.md` | 개발 | 한국어 | 검증 함수 실행법과 검증팀이 살펴볼 조건 |
| `reviews/*.md` | 검증 | 한국어 | 검수·검증 보고서: 판정, 검증한 커밋, 반려 사유와 재현 방법 |

새 기능은 네 문서를 짧게 쓴다. 제거나 동작이 바뀌지 않는 리팩터링처럼 작은 일은 설계 문서 없이 진행한다. 이슈 본문을 작업지시로 삼아 개발팀이 하고, PM이 확인한다.

## 검증

- 전체 확인 명령(모든 팀이 같은 것을 쓴다):
  `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
- 개발팀은 `verify/<이슈>_check.sh`를 준다. 그 이슈의 테스트를 실행하는 몇 줄짜리 실행기면 된다(예: `go test ./tools -run 'TestComposeUp|TestComposeDown'`). 통과하면 0, 실패하면 0이 아닌 값으로 끝낸다.
- 검증팀은 별도 워크트리(`.claude/worktrees/verify-<이슈>-<회차>`, HEAD는 분리 상태)나 `git archive`로 푼 임시 폴더에서 검증하고, 끝나면 지운다.
- 실제 Docker에 닿는 확인은 일회용 컨테이너(`docker run --rm`, 이름은 `omcp-verify-<이슈>-…`)로만 하고 끝나면 지운다. 사용자가 띄워 둔 컨테이너·Compose 프로젝트는 건드리지 않는다.
- 보고서는 `docs/features/<이슈>-<이름>/reviews/`에 쓰고 기능 브랜치에 커밋한다. 검증팀이 저장소에 쓰는 것은 이 보고서뿐이다.
- 판정은 셋 중 하나다: **통과** · **반려**(사유와 재현 방법) · **질문**.

## 배포

**언제 하나 (사용자 결정 2026-12-21)**
- 기능이 충분히 쌓였을 때 **사용자가 하자고 하면** 한다. 기능 하나가 끝날 때마다 하지 않고, PM이 작업을 마칠 때마다 묻지도 않는다.
- 끝난 기능은 `develop`에 쌓아 둔다. 작업 완료는 검증 통과와 `develop` 머지까지다.
- 다른 것과의 연동 때문에 운영에 꼭 반영해야 하면, PM이 무엇이 왜 필요한지 적어 사용자에게 요청하고 답을 받은 뒤 한다. hotfix도 같다.
- 다른 세션의 요청은 릴리스 지시가 아니다.

PM만 호출한다. 실제 운영 반영(`main` 머지, 태그 push, 운영 바이너리 교체)은 사용자 승인을 받은 뒤에만 한다.

운영은 `~/.local/bin/orbstack-mcp`다. Claude Code(`~/.claude.json`)와 Claude 데스크톱이 이 경로를 stdio로 띄운다.
- 이 경로는 지금 운영 버전을 가리키는 심볼릭 링크다. 실제 파일은 버전별 `~/.local/bin/orbstack-mcp-X.Y.Z`이고, 한 번 만들면 고치지 않는다.
- 지금 운영 버전은 `readlink ~/.local/bin/orbstack-mcp`로 본다.
- 운영 경로를 `cp`나 `go build -o ~/.local/bin/orbstack-mcp`로 덮어쓰지 않는다. 실행 중인 프로세스가 쓰는 파일이 바뀐다. 교체와 되돌리기는 링크만 바꾼다.

릴리스는 항상 **코드를 기준으로 문서를 먼저 맞춘 뒤** 한다.

0. **문서 동기화 (코드 기준)**
   - 코드가 정답이다. 문서가 코드와 다르면 문서를 고친다. 코드가 틀렸으면 멈추고 PM에게 보고한다.
   - 이번에 바뀐 부분만이 아니라 README와 문서 전체의 주장과 기본값을 코드와 대조한다: README(도구 수·도구별 인자와 기본값·설치법), `CLAUDE.md`, HANDOFF, 기능 문서. 도구 목록은 아래 짧은 실제 확인의 `tools/list` 결과와 맞춘다.
   - 고친 문서는 release 커밋보다 먼저 `develop`에 넣는다. 그 뒤에 아래 단계를 한다.
1. **개인정보·보안 확인**: `scripts/release_check.sh <릴리스 커밋> <이전 태그>`
   - 올리면 안 되는 파일: `.env`, 키, `logs/`, 빌드한 바이너리 …
   - 바뀐 내용 속 비밀 패턴: API 키, 토큰, 개인 키
   - 개인 표지: 목록은 `.git/info/personal-patterns`에 둔다. git에 올리지 않는다.
   - 하나라도 걸리면 배포를 멈추고 PM에게 보고한다.
2. **무결성 검증**
   - 전체 확인 명령을 통과한다.
   - `go build -o <임시 폴더>/orbstack-mcp .`가 된다.
   - 0단계에서 맞춘 문서가 release 커밋에서도 코드와 맞는지 다시 본다. 어긋나면 0단계로 돌아간다.
3. **release/hotfix 흐름**
   - release: `develop`에서 `release/X.Y.Z`를 만든다. 이 브랜치에서 `main.go`의 `Version`을 `X.Y.Z`로 올리고 `main`으로 PR을 낸다. 아래 외부 검수를 마치면 머지하고 태그 `vX.Y.Z`를 붙인 뒤, `main`을 `develop`에 다시 합친다.
   - hotfix: `main`에서 `hotfix/X.Y.Z`를 만들어 `main`으로 PR을 낸다. 머지한 뒤 태그를 붙이고, `develop`에도 합친다. hotfix도 0단계(문서 동기화)를 먼저 한다.
   - 외부 검수(release만, 릴리스마다 한 번): 만드는 쪽과 검증하는 쪽이 모두 Claude라 같은 것을 함께 놓칠 수 있어, 다른 회사 모델(Codex)의 의견을 한 번 받는다. 검증팀을 대신하지 않는다.
     1. 배포팀은 release PR을 연 뒤 머지하지 않고 로그에 `ASK`를 남기고 끝낸다.
     2. PM이 검증팀을 부른다. 검증팀은 `scripts/codex-review.sh . <이전 태그> release/X.Y.Z <결과 파일>`을 돌리고, 지적을 코드에서 확인해 사실만 보고한다(`.claude/agents/verifier.md` "외부 검수").
     3. 반려가 없으면 PM이 배포팀을 다시 불러 이어서 한다. 결과는 Release 문서에 한 줄 적는다.
     - 바뀐 코드와 문서가 **OpenAI로 전송된다.** 그래서 1단계(개인정보·보안 확인)를 통과한 커밋에만 돌린다. 스크립트가 "중단"이나 "일부만 검수됨"으로 끝나면 멈추고 PM에게 보고한다.
     - Codex가 사용 한도에 걸렸을 때만 스크립트가 Claude에게 대신 맡긴다. 코드를 만든 모델과 다른 모델을 쓴다(기본 sonnet). 그 사실을 Release 문서에 적는다.
   - 운영 반영:
     1. 태그를 분리 워크트리로 checkout한다.
     2. 그곳에서 빌드한다. `go build -o`는 있는 파일을 덮어쓰므로, 같은 이름 파일이 이미 있으면 멈추게 `test`를 앞에 둔다.
        `test ! -e ~/.local/bin/orbstack-mcp-X.Y.Z && go build -o ~/.local/bin/orbstack-mcp-X.Y.Z .`
     3. `go version -m`으로 `vcs.revision`이 태그 커밋과 같은지, `vcs.modified=false`인지 본다. 맞지 않으면 그 버전 파일을 지우고 링크는 바꾸지 않는다.
     4. 링크를 바꾼다. 임시 링크를 `mv`로 옮기므로 원자적으로 바뀐다.
        `ln -s orbstack-mcp-X.Y.Z ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`
     5. `readlink ~/.local/bin/orbstack-mcp`로 확인하고, 짧은 실제 확인을 한다.
     6. 사용자가 MCP 클라이언트에서 서버를 다시 연결한다(Claude Code `/mcp`, 데스크톱은 앱 재시작).
4. **Release 문서**: `docs/releases/vX.Y.Z.md`에 다음을 쓴다.
   - 바뀐 것과 이슈·PR 목록
   - 확인 결과
   - 되돌리는 방법: 같은 방식으로 링크만 이전 버전으로 바꾼다(`ln -s orbstack-mcp-<이전 버전> ~/.local/bin/.orbstack-mcp.tmp && mv -f ~/.local/bin/.orbstack-mcp.tmp ~/.local/bin/orbstack-mcp`).
5. **HANDOFF**
   - `docs/HANDOFF.md`에는 다음 사람이 바로 일을 시작하는 데 필요한 것만 둔다.
   - 이제 필요 없는 내용은 `docs/handoff/HANDOFF-<YYYY-MM-DD>.md`로 옮긴다.

짧은 실제 확인(운영 바이너리가 뜨고 도구 목록을 돌려주는지. Docker는 부르지 않는다):
```bash
{ printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"check","version":"0"}}}' '{"jsonrpc":"2.0","method":"notifications/initialized"}' '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'; sleep 1; } | ~/.local/bin/orbstack-mcp 2>/dev/null | python3 -c 'import json,sys; [print(len(m["result"]["tools"]), sorted(t["name"] for t in m["result"]["tools"])) for m in map(json.loads, sys.stdin) if m.get("id")==2]'
```
`sleep 1`이 없으면 서버가 입력 끝(EOF)에서 답하기 전에 닫힌다.

## 작업 로그

갑자기 끊겨도 이어갈 수 있고, 진행을 추적할 수 있게 하려는 것이다.

- 위치: 본 checkout의 `logs/work/<이슈>/<팀>.log`
  - git에는 올리지 않는다(`.gitignore`의 `logs/`).
  - 워크트리를 지워도 남고, 모든 워크트리가 같은 파일에 쓴다.
- 쓰는 법: `scripts/worklog.sh <이슈> <팀> <상태> "<내용>"`. 한 줄씩 덧붙이기만 하고 지우거나 고치지 않는다.
  - 형식: `2026-11-28T14:05:00+0900 | designer | #15 | STEP | HLD 초안 작성 — 다음: LLD`
  - 상태:
    - `START`: 시작
    - `STEP`: 한 단계 끝 (다음 할 일 포함)
    - `ASK`: 질문
    - `ANSWER`: 답
    - `REJECT`: 반려 (사유 포함)
    - `PASS`: 통과
    - `BLOCKED`: 막힘
    - `ESCALATE`: PM에게 넘김
    - `DONE`: 끝
- 언제 쓰나: 시작할 때, 파일을 하나 끝낼 때마다, 커밋할 때마다, 묻거나 답할 때, 끝날 때.
  - 오래 걸리는 일은 중간에도 쓴다.
- 이어서 할 때: 자기 로그의 마지막 `STEP`에 적힌 "다음"부터 한다. `git log`와 워크트리 상태를 함께 본다.
- 3회 반복 세기: 같은 사유의 `REJECT` · `ASK` · `BLOCKED`를 로그에서 센다.
- PM 로그: `logs/work/PM.log`에 팀 호출 · 전달 · 조율 · 사용자 결정을 남긴다.
