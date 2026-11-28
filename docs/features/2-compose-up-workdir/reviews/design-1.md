# 설계 검수 1회차 — #2

- 판정: **통과**
- 검수한 커밋: `8a3e5d0` (feature/2-compose-up-workdir)
- 날짜: 2026-11-28
- 대상: SRS.md, HLD.md, LLD.md, WORK_ORDER.md, QUESTIONS.md (이슈 #2 본문, 현재 코드 `tools/compose_up_down.go`·`tools/compose_up_down_test.go`·`tools/schema_test.go`·`docker/`와 대조)

## 확인 항목 (verifier.md "설계 검수")
- 요구사항 → 작업지시: FR-1·2·3·5 → Task 1, FR-4·6 → Task 2, AC-4·5(설명·README·CLAUDE.md) → Task 3, 검증 함수 → Task 4. 빠진 것 없음.
- 받아들이는 조건 시험 가능: AC-1은 `mock.Calls()` 길이 1과 키 일치로, AC-2는 기존 테스트로, AC-3은 문장·`errors.Is`로, AC-4는 `TestToolsList_Required`(표 그대로; `omitempty`를 빠뜨리면 `required`가 늘어 실패함을 확인)로 시험된다.
- 문서끼리 일치: 인자 이름 `working_dir`, 선택(`omitempty`), `project` 필수, 오류 문장, 도구 설명, mock 키(`compose --project-directory /home/user/myproject -p myproject up -d web`, 지금 코드의 인자 순서와 같음)가 SRS·HLD·LLD·WORK_ORDER에서 같다. README 102행·CLAUDE.md 58행 위치도 맞다. 도구 수 13은 `register.go`(12 호출, compose_up/down은 한 호출에 2개)와 맞다.
- 범위: 선택 인자 하나와 오류 문장 정리뿐이다. `-f`, `compose_down`의 `working_dir`, 경로 검사, 캐시를 넣지 않았다. 범위 넘침 없음.
- 코드 구조: args → `handleComposeUp` → `registerComposeUpDown`, `docker.Executor` 그대로. 시그니처 변경 없음.
- 반려 기준 4개: 해당 없음. `-p <project>`가 늘 붙으므로 다른 프로젝트 컨테이너를 바꾸지 않고(아래 실험 2), 출력에 새로 실리는 비밀 없음.

## docker compose 동작 직접 확인 (v5.5.0)
스크래치 임시 폴더에 `name: omcp-verify-2-q`, 서비스 하나(`alpine:latest`, `pull_policy: never`, `sleep`)인 `compose.yaml`을 두고, 일회용 프로젝트 `omcp-verify-2-p`로만 `up`/`down`했다. (`docker compose config --services`는 훅이 막아 쓰지 않았다.)
1. compose 파일 찾기: `-f` 없이 `--project-directory <dir>`이면 cwd가 아니라 그 폴더 기준으로 찾는다. cwd에 compose 파일이 있어도 빈 폴더를 주면 `no configuration file provided: not found`(exit 1).
2. `-p` 우선: 파일에 `name: omcp-verify-2-q`가 있어도 `-p omcp-verify-2-p`로 올린 컨테이너의 project 라벨은 `omcp-verify-2-p`이고 `omcp-verify-2-q` 컨테이너는 생기지 않았다. HLD 주장 맞음.
3. 상대 경로: `--project-directory proj`는 cwd가 그 부모일 때만 성공하고 다른 cwd에선 not found. 라벨에는 절대 경로로 남는다. 셸이 없으므로 `~`는 펼쳐지지 않는다(`~/…` → not found). HLD 주장 맞음.
4. 빈 폴더·없는 폴더·`~` 경로의 `up`은 모두 `no configuration file provided: not found`, exit 1로 아무것도 만들지 않았다(HLD가 추정만 한 부분 확인).
5. 버그 재현과 해결: `down` 뒤 `ps -a --filter label=…project=omcp-verify-2-p`가 비어 있고(지금 `discoverWorkDir` 실패 원인), 같은 상태에서 `--project-directory <절대 경로> -p omcp-verify-2-p up -d`(설계가 부를 인자)는 성공했다.
- 정리: 프로젝트를 `down`했고 `omcp-verify-2` 컨테이너·네트워크가 남지 않았음을 확인, 임시 폴더를 지웠다.

## 메모 (반려 아님)
- HLD "그 폴더에서 찾는다"는 덜 정확하다: compose는 `--project-directory`에서 **부모 폴더로 올라가며** compose 파일을 찾는다. compose 파일이 없는 하위 폴더(`proj/sub`)를 주면 부모의 `compose.yaml`로 올라가고, 라벨 `working_dir`에는 하위 폴더가 남았다. 프로젝트 이름은 여전히 `-p`라 다른 프로젝트는 건드리지 않는다. 검사는 넣지 말고 HLD 문장만 고치면 된다(선택).
- `-p` 우선은 이제 문서가 아니라 실제 실행으로도 확인됐다고 HLD에 적어도 된다.
- QUESTIONS.md 1(`compose_down`의 `working_dir`)은 답이 비어 있다. 설계는 (가)로 되어 있어 개발을 막지 않으며, 사용자 승인 때 함께 정하면 된다.
- 사용자가 `working_dir`를 다른 프로젝트 폴더로 잘못 주면 그 파일의 서비스가 `project` 이름으로 새로 뜬다(포트·`container_name` 충돌 시 compose 오류). 원칙대로 오류를 그대로 돌려주면 된다.
