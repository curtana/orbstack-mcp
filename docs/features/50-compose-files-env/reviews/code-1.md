# 코드 검증 1회차 — #50 `files`·`env`

- 판정: **통과**
- 검증한 커밋: `8cc1c86` (개발 커밋 `974f7fc..8cc1c86`, Task 1~6)
- 날짜: 2026-12-16
- 검증 장소: 분리 워크트리 `.claude/worktrees/verify-50-c1`(끝나고 지움). 실제 확인은 그 밖의 임시 폴더(끝나고 지움)

## 확인한 것
- 전체 확인 명령(`gofmt`·`go vet`·`go test ./...`) 통과.
- `verify/50_check.sh` 종료 코드 0. PASS 50줄(VERIFY와 같음). VERIFY에 적힌 새 테스트 15개와 `TestToolsList_Required`가 모두 `--- PASS`.
- 기존 테스트: `tools/*_test.go`에서 지운 줄이 0이다. 기존 `On` 키와 `TestToolsList_Required` 표는 그대로다(AC-6).
- 설계와 코드: `ExecCombinedEnv`(`append(os.Environ(), env...)`, 오류 문구에 env 없음), `Mock.Envs`, `composeEnv`(정렬, 빈 이름과 `=` 포함 시 오류), `composeFileArgs`(`IsAbs`면 그대로, 아니면 `Join`), 세 핸들러의 순서(필수값 검사 → env 검사 → 작업 폴더 → `-p` 뒤 `-f` → 하위 명령), 스키마 태그, 도구 설명이 LLD §1~7과 같다.
  - VERIFY "설계와 다르게 한 곳" 세 개는 설명 문구, 변수 선언, 문장 자리만 다르고 동작은 같다.
- 기존 동작: `ExecCombined`는 `ExecCombinedEnv(ctx, nil, …)`를 부른다. 이때 환경은 서버 환경 그대로다(`TestCLIExecCombined_InheritsEnviron`). files·env가 없을 때의 인자도 지금과 같다(`_NoEnvPassesNil`). 다른 도구는 계속 `ExecCombined`를 쓴다.
- README(Compose & Events·Control 표, Arguments 표 3줄)와 `CLAUDE.md`(`docker/` 문단, "Compose project discovery" 줄)가 LLD §8 문구와 같고 코드와 맞는다(AC-8).
- 비밀·개인정보: 바뀐 줄에서 개인 표지 패턴(`.git/info/personal-patterns`)에 걸린 것이 0건이다. 홈 경로·토큰·키 패턴도 0건이다. 예시는 `APP_ACCT`, `/srv/app`, `/home/user/myproject`뿐이다.

## 실제 확인
검증 커밋을 임시 폴더에 빌드했다. 그 바이너리를 작업 폴더가 아닌 다른 cwd에서 stdio로 띄웠다.
- 쓴 리소스: 일회용 프로젝트 `omcp-verify-50-c1`, `alpine:3.20`, `pull_policy: never`, 라벨 `${OMCP_V50_VAL:-unset}`.
- 끝난 뒤 `omcp-verify-50*` 컨테이너·네트워크·볼륨은 0개다.

| 호출 | 결과 |
|---|---|
| `tools/list` | 도구 18개. 세 도구 모두 `files`(문자열 배열)와 `env`(문자열 값 객체)가 있고, required는 전과 같다 |
| `compose_up` (`working_dir`, 상대 `files`, `env` a1) | 뜸. 라벨이 a1이고 `config_files`는 절대 경로다 |
| `compose_up` / `compose_service` up에 env 이름 `A=B` | `IsError` `env name "A=B" is invalid` |
| `compose_down`에 env 이름 `""`, 없는 프로젝트 | `IsError` `env name "" is invalid`. "no containers"보다 먼저 나오므로 docker를 부르기 전에 검사한다 |
| `compose_service` up (탐색, 상대 `files`, `env` b2) | 다시 만들어지고 라벨이 b2로 바뀐다 |
| `compose_service` stop·restart, `-f` 없음 | 동작한다(HLD 사실 3) |
| `compose_service` stop(상대 `files`)·restart(절대 `files`), `env` 있음 | 동작한다 |
| `compose_down`, `-f` 없음 | 컨테이너와 네트워크가 지워진다 |
| `compose_up`, 없는 `files` | `IsError`. docker 오류 `open <dir>/missing.yaml: no such file or directory`가 그대로 온다 |
| `compose_up`(env c3) → `compose_down`(`files`·`env`, `remove_volumes`) | 뜬 뒤 지워진다 |

모든 결과 텍스트에 `env` 값(`lblaa1x`·`lblbb2x`·`lblcc3x`)이 없다(AC-5). 다른 컨테이너·프로젝트는 건드리지 않았다.

## 메모 (반려 사유 아님)
- `compose_down`의 도구 설명은 "Discovers the project's working directory from existing containers"로 그대로다. 상대 `files`가 찾은 폴더와 합쳐진다는 것은 공통 문장에서 알 수 있다. 따로 고칠 필요는 없다.
