# VERIFY — #50 compose_up·compose_down·compose_service에 `files`·`env`

## 실행
```sh
verify/50_check.sh          # 어디서 불러도 된다. 통과하면 0. Docker를 부르지 않는다
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```
`-v` 출력에 아래 새 테스트가 모두 `--- PASS`여야 한다(`go test -run`은 맞는 테스트가 없어도 `ok`이므로 이름을 본다). 기존 compose·`TestCLIExec*` 테스트와 `TestToolsList_Required`도 함께 돈다(최상위 41개, 하위 포함 PASS 50줄).
- `docker`: `TestCLIExecCombinedEnv_AddsToEnviron`, `_Overrides`, `TestCLIExecCombined_InheritsEnviron`, `TestMockExecCombinedEnv_RecordsEnv`, `TestCLIExec_MissingBinaryNamedInError`(ExecCombinedEnv 단언 추가)
- `tools`: `TestComposeEnv`, `TestComposeFileArgs`, `TestHandleComposeUp_FilesEnv`, `_FilesDiscovered`, `_InvalidEnvName`, `_NoEnvPassesNil`, `TestHandleComposeDown_FilesEnv`, `_InvalidEnvName`, `TestHandleComposeService_FilesEnv`(up/stop/restart), `_InvalidEnvName`

## 살펴볼 조건 (SRS AC)
- AC-1: `TestHandleComposeUp_FilesEnv`의 Mock 키와 `Envs()[0]`(이름순).
- AC-2: `TestHandleComposeDown_FilesEnv`, `TestHandleComposeService_FilesEnv`, `TestHandleComposeUp_FilesDiscovered`(찾은 폴더와 합침). `-f`는 `-p <project>` 바로 뒤.
- AC-3: `TestComposeFileArgs`(절대 경로 그대로, 순서 유지).
- AC-4: `*_InvalidEnvName` 셋은 `len(mock.Calls()) == 0`(down은 탐색도 없음). 검사는 작업 폴더 찾기보다 먼저다.
- AC-5: `_FilesEnv`가 결과에 `18080`이 없음을 단언한다. `CLI` 오류 문구에 env가 없다(`TestCLIExec_MissingBinaryNamedInError`).
- AC-6: 기존 테스트의 `On` 키와 `TestToolsList_Required` 표를 바꾸지 않았다.
- AC-7: `TestCLIExecCombinedEnv_*`, `TestCLIExecCombined_InheritsEnviron`(`sh -c`).
- AC-8: README(Compose & Events·Control 표, Arguments 표 3줄)와 `CLAUDE.md`(`docker/` 문단, "Compose project discovery" 줄)가 LLD §8 문구 그대로다.

## 개발팀이 한 실제 확인 (한 번, 결과만)
임시 폴더에 빌드한 바이너리를 다른 폴더(cwd)에서 stdio로 띄워, 일회용 프로젝트 `omcp-verify-50-dev`(alpine:3.20, `pull_policy: never`, 라벨 `${OMCP_V50_VAL}`)에 상대 `files`로 compose_up(env a1) → 라벨 `a1`, `env {"A=B":…}` → `IsError` `env name "A=B" is invalid`, compose_service up(files·env b2, 탐색) → 다시 만들어지고 라벨 `b2`, compose_service stop(files 없이) → 동작, compose_down(files·env) → 지워짐. 끝난 뒤 `omcp-verify-50*` 컨테이너·네트워크 0개, 임시 폴더·바이너리 지움.

## 설계와 다르게 한 곳
- `env` 스키마 설명: LLD §2 문구에 PM 요청(설계 검수 메모)대로 `Values are strings (e.g. a port as "18080").`를 덧붙였다. "do not put secrets here"는 LLD 문구에 이미 있다. 설명 문구만 바뀌고 동작은 같다.
- `handleComposeUp`·`handleComposeService`의 작업 폴더 블록에서 `var err error`를 뺐다. 앞에서 `env, err := composeEnv(...)`로 `err`를 이미 선언해서다(동작 같음).
- `CLAUDE.md`의 Mock 문장은 `mock.OnResult(…)` 문장 뒤에 붙였다(둘 다 Mock 설명이라 그 끝).
