# 설계 검수 1회차 — #50 compose_up·compose_down·compose_service에 `files`·`env`

- 판정: **통과**
- 검증한 커밋: `75f11ef` (feature/50-compose-files-env)
- 날짜: 2026-12-16
- 대상: SRS, HLD, LLD, WORK_ORDER, QUESTIONS
- 검증 위치: 분리 워크트리 `.claude/worktrees/verify-50-d1`(끝나고 지움), 실제 확인은 스크래치 임시 폴더

## 확인한 것

### 요구사항 → 작업지시서
- FR-1~FR-7, AC-1~AC-8이 모두 WORK_ORDER Task 1~6의 테스트나 완료 조건으로 이어진다.
  - AC-1: `TestHandleComposeUp_FilesEnv`
  - AC-2: `TestHandleComposeDown_FilesEnv`, `TestHandleComposeService_FilesEnv`(up/stop/restart), `TestHandleComposeUp_FilesDiscovered`
  - AC-3: `TestComposeFileArgs`
  - AC-4: `*_InvalidEnvName` 셋, `TestComposeEnv`
  - AC-5: FilesEnv 테스트의 "`18080` 없음"
  - AC-6: 기존 키와 `TestToolsList_Required` 표를 바꾸지 말라는 지시
  - AC-7: `TestCLIExecCombinedEnv_*`
  - AC-8: Task 5
- 모두 Mock이나 짧은 `sh -c` 실행으로 시험할 수 있다.

### 실제 동작 (Docker Compose v5.5.0, 일회용 프로젝트 `omcp-verify-50-d1`, alpine:3.20, `pull_policy: never`, 끝나고 지움)
설계대로 만들 때 나올 인자를 다른 폴더(cwd)에서 그대로 실행했다.
- 상대 `-f compose.acct.yaml` + `--project-directory <dir>`: `open <cwd>/compose.acct.yaml: no such file or directory`. HLD 사실 1과 같다. 그래서 `filepath.Join`이 필요하다는 설계가 맞다.
- `compose --project-directory D -p P -f D/compose.acct.yaml up -d --build`, 환경 `OMCP_V50_VAL=a1`: 컨테이너가 뜨고 라벨 `${OMCP_V50_VAL}`가 `a1`로 치환된다. `working_dir` 라벨은 `D`이므로, 뒤에 부르는 down·service의 탐색도 같은 폴더를 찾는다.
- `-f` 위치(`-p` 뒤, 하위 명령 앞)가 전역 옵션 자리라 그대로 받아진다.
- 작업 폴더에 기본 compose 파일이 없어도, `-f` 없이 `stop app`·`restart --no-deps app`·`down`이 프로젝트 이름으로 동작한다(HLD 사실 3).
- `-f`+env(`b2`)로 `up -d --no-deps app`: 다시 만들어지고 라벨이 `b2`로 바뀐다.
- `-f`+env로 `down --volumes`: 정상 동작한다.
- 끝난 뒤 `omcp-verify-50*` 컨테이너와 네트워크가 남지 않았다.
- env를 덮어쓰는 순서: `os/exec`는 `Cmd.Env`에 같은 키가 겹치면 마지막 값을 쓴다(문서에 적힌 동작). `append(os.Environ(), env...)`면 `env`가 이긴다. 서버 환경을 이어받는지와 덮어쓰는지는 Task 1 테스트(`sh -c`)가 확인한다.

### 기존 동작 유지
- `CLI.ExecCombined`가 `ExecCombinedEnv(ctx, nil, …)`로 넘긴다. `cmd.Env = append(os.Environ(), nil...)`은 `cmd.Env == nil`일 때와 같은 환경이고, 오류 문구도 바뀌지 않는다. `TestCLIExec_MissingBinaryNamedInError`는 그대로 남는다.
- `Mock.ExecCombinedEnv`는 같은 `On` 키와 같은 `calls` 기록을 쓴다. 기존 compose 테스트 키(`compose --project-directory … -p … up -d` 등)는 files·env가 없으면 바뀌지 않는다.
- `Executor`를 구현한 것은 `CLI`와 `Mock` 둘뿐이다(검색으로 확인). 다른 도구는 계속 `ExecCombined`를 부르므로 영향이 없다.
- 기준 커밋에서 전체 확인 명령이 통과했다.

### 문서 사이
- SRS·HLD·LLD·WORK_ORDER 사이에서 인자 이름(`files`, `env`), 선택 여부(`omitempty`, required 그대로), 시그니처 `ExecCombinedEnv(ctx, env []string, args ...string)`, `-f` 위치, env 정렬·오류 문구(`env name %q is invalid`, `container_run`과 같음), 검사 순서(env 검사 → 작업 폴더 찾기)가 서로 맞는다. 그래서 `TestHandleComposeDown_InvalidEnvName`의 "탐색도 없음"과 맞는다.
- 지금 코드 구조(args → handleXxx → registerXxx, `docker.Executor`), `newComposeServiceMock`·`lastCall` 같은 패키지 헬퍼와 맞는다.
- LLD §2 태그로 `jsonschema-go`(v0.4.3) 스키마를 따로 만들어 봤다. 오류 없이 `files: ["null","array"] of string`, `env: object, additionalProperties string`이 나오고, required는 `project`만이다.
- README(Compose & Events·Control 표, Arguments 표)와 `CLAUDE.md`(`docker/` 문단, "Compose project discovery" 줄) 제안 문구는 실제 있는 자리와 맞고 설계 동작과 같다.
- 범위: 요청 밖의 도구·인자·검사가 없다. env 이름 검사는 `A=B`가 다른 변수를 조용히 설정하는 기능 오류를 막는 것이라 범위 안이다. 경로 검사와 위험 변수 차단은 넣지 않았다(이슈의 "정할 것" 두 개에 답함).
- 비밀·개인정보: 바뀐 문서에 실제 프로젝트 이름, 경로, 사용자 표지가 없다(예시 `APP_ACCT`, `/srv/app`). 개인 표지 패턴에 걸린 것이 0건이다.

## 메모 (반려 사유 아님)
- `env` 값은 스키마상 문자열이다. 클라이언트가 `"APP_ACCT_PORT": 18080`처럼 숫자를 주면 SDK가 `validating "arguments"` 오류를 낸다. 설명에 "string values"를 적어 두면 한 번 덜 헤맨다.
- `compose_service` up에서 `files`는 주고 `env`를 빠뜨리면, 변수가 기본값으로 치환된 채 그 서비스를 다시 만든다(HLD 사실 4, 요청한 서비스 안의 일). 도구 설명의 "같은 files·env를 준다"로 충분하다고 본다.
- `files`에 빈 문자열을 넣으면 `-f <workDir>`(폴더)가 넘어가 docker 오류가 된다. LLD에 적힌 대로라 그대로 둬도 된다.
- 실제 확인을 VERIFY에 넣을 때는 이번처럼 `-f` 없는 stop·restart·down도 한 번 돌려 보면 HLD 사실 3이 다시 확인된다(선택).
