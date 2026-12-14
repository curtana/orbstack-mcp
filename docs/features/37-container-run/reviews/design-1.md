# 설계 검수 1회차 — #37 `container_run`

- 판정: **반려** (1건)
- 검증한 커밋: `48a780d` (설계 `40b7cd9` + PM 답), 기준 코드 develop `819bb20`
- 날짜: 2026-12-14
- 검수 위치: 분리 워크트리 `.claude/worktrees/verify-37-1` (끝나고 지움)

## 반려

### R1. `.secrets`·`run/secrets`·`docker.sock` 거절이 대소문자만 바꾸면 통과한다 (LLD §3 `blockedPath`)

- 기준: 요청한 기능이 동작하지 않는다(이슈 "안전 조건": 경로에 `.secrets`·`run/secrets`가 들어 있으면 거절, docker.sock은 마운트 경로로도 거절). 비밀이 샐 수 있다(마운트한 `.secrets` 안의 파일을 컨테이너가 읽으면 출력이 LLM으로 간다).
- 사유: `blockedPath`는 `strings.Contains`로 대소문자를 가려 비교한다. 이 Mac의 기본 파일 시스템(APFS, 대소문자 구분 없음)에서는 `root/.SECRETS`가 실제 `root/.secrets` 폴더를 가리킨다. 그런데 `filepath.EvalSymlinks`는 대소문자를 실제 이름으로 바꾸지 않고 적힌 대로 돌려준다. 그래서 4단계(적힌 경로)와 6단계(실제 경로) 검사가 둘 다 통과한다. 이 경로는 루트 안이므로 7단계도 통과하고, docker에는 `source=<root>/.SECRETS`가 넘어간다. `Run/Secrets`, `Docker.Sock`도 같다.
- 재현 (Docker 없이, LLD §3 함수를 그대로 옮긴 Go 프로그램):
  ```
  mkdir -p $S/root/.secrets $S/root/run/secrets && touch $S/root/docker.sock
  # blocked(p) = Contains(p,".secrets")||Contains(p,"run/secrets")||Contains(p,"docker.sock")
  # host마다 clean → EvalSymlinks → blocked(clean), blocked(real), 루트 아래인지
  host=/.SECRETS    real=/.SECRETS    err=<nil> blocked(clean)=false blocked(real)=false underRoot=true
  host=/Run/Secrets real=/Run/Secrets err=<nil> blocked(clean)=false blocked(real)=false underRoot=true
  host=/Docker.Sock real=/Docker.Sock err=<nil> blocked(clean)=false blocked(real)=false underRoot=true
  host=/.secrets    real=/.secrets    err=<nil> blocked(clean)=true  blocked(real)=true  underRoot=true
  ```
  `ls -d $S/root/.SECRETS`도 성공한다. `diskutil info /System/Volumes/Data`의 Personality는 `APFS`다. 대소문자를 구분하는 볼륨이면 `Case-sensitive APFS`로 나온다.
- 기대: 대소문자만 다른 경로도 거절한다. 예를 들어 `blockedPath`가 `strings.ToLower(p)`에 대해 검사한다. 고칠 곳은 LLD §3 `blockedPath` 한 줄과 WORK_ORDER Task 3 `TestHandleContainerRun_Rejects`에 넣을 `root/.SECRETS`(→ `is not allowed`) 한 줄이다. 필요하면 SRS FR-8·README 문장에 "대소문자 무시"를 적는다.

## 확인한 것 (문제 없음)

- **허용 루트 경계**: `real == r || HasPrefix(real, r+"/")`라서 루트 `/a/tmp`는 `/a/tmpx`를 받지 않는다.
  - `..`·끝 슬래시는 `filepath.Clean`과 `EvalSymlinks`가 정리한다. 상대 경로는 3단계에서 거절한다. 루트 밖을 가리키는 심볼릭 링크는 실제 경로로 비교하므로 걸린다(WO 시험 `root/out`, `root/../outside`, `root/hidden`).
  - 루트가 없거나 상대 경로면 그 항목을 건너뛴다. 모두 건너뛰면 마운트를 거절한다(안전한 쪽).
  - docker에 넘기는 경로는 검사한 `real`과 같다.
- **`--mount` 쉼표 거절 근거**: 실제로 확인했다(docker 29.8.2). 없는 이미지와 `--pull never`를 써서 컨테이너는 만들지 않았다.
  - `type=bind,source=/nonexistent-omcp,target=/x,bogus`를 넘기면 `invalid field 'bogus' must be a key=value pair`가 난다. 쉼표 뒤를 새 키로 읽는다는 뜻이다. 그래서 쉼표가 있으면 키를 덧붙이거나 덮어쓸 수 있다.
  - `container` 값의 쉼표는 2단계에서, 실제 경로의 쉼표는 6단계에서 거절한다.
- **줄바꿈으로 루트를 벗어날 수는 없다**: `--mount` 값은 CSV로 읽고 첫 줄만 쓴다(아래 메모 M2).
  - `source`에 줄바꿈이 있으면 그 뒤의 `target`이 잘린다. 시험해 보니 `field Target must not be empty`로 docker가 실패한다.
  - 루트 아래에 `..\nx` 같은 이름이 있어도 docker로 넘어가는 것은 없다.
- **인자 주입**
  - `image`가 `-`로 시작하면 거절한다.
  - `--name`·`--user`·`--pull`·`--network`·`-e`는 값을 다음 인자에서 그대로 받는다(pflag). 그래서 `-`로 시작하는 값이 플래그로 읽히지 않는다. 잘못된 값은 docker가 125로 거절한다.
  - 이미지 뒤의 `command`는 플래그로 읽히지 않는다. `docker run … omcp-verify-37-noimage:none --bogus-flag`는 `No such image`로 끝나고 unknown flag 오류가 나지 않았다.
  - `-e`에는 늘 `이름=값`을 넘기므로 호스트 환경 변수가 새어 들어가지 않는다. 빈 이름과 `=`가 든 이름은 거절한다.
- **받지 않는 인자**: privileged·cap-add·device·pid·ipc·포트 인자가 없다. `network`는 `none`·`bridge` 말고는 거절한다(`host`, `container:…`, 사용자 네트워크).
- **시간 초과 정리**
  - `kill <name>`은 도구가 만든 `<prefix>-<8자리 16진수>` 이름 하나만 겨눈다(WO `TimeoutKills`에서 호출 2개, 두 번째가 `kill omcp-run-abcd1234`).
  - 머리말과 오류에는 env 값이 실리지 않는다. `CLI.ExecResult`와 기존 `Exec`의 오류에는 `args[0]`만 들어간다. WO `EnvValueNotEchoed` (a)(b)(c)가 이를 확인한다.
- **`ExecResult` 추가**
  - `Executor`를 구현하는 것은 `CLI`와 `Mock` 둘뿐이고, `Mock`은 `NewMock()`으로만 만든다(직접 `Mock{}` 리터럴 없음). 기존 메서드는 바뀌지 않는다.
  - `exec sleep 5` 시험은 자식이 파이프를 붙잡지 않으므로 빨리 끝난다.
  - `--rm`은 daemon이 처리하므로, CLI가 죽은 뒤 kill해도 컨테이너는 지워진다.
- **플래그 유효성** (`docker run --help`, 29.8.2): `-d`, `--rm`, `--name`, `--pull`, `--network`, `--read-only`, `-u/--user`, `-e/--env`, `--mount`가 모두 있다. `claude mcp add`에 `-e, --env`가 있다.
- **문서끼리, 코드와**
  - 도구 이름, 인자 JSON 이름, 필수 여부(`image`, 항목의 `host`·`container`)가 SRS·LLD·WO에서 같다.
  - 바꿀 README·CLAUDE.md 원문(`**17 tools**`, `Control` 표, Arguments 표의 `compose_service` 줄, `Cursor` 절, CLAUDE.md의 `exposes 17 tools`·`17 tool handlers`·`Exec`/`ExecCombined` 문장)이 지금 코드에 그대로 있다.
  - SRS "현재 상태"의 `container_exec`·`container_stop` 흐름은 코드와 맞는다. `container_exec`는 `exec [--user] [--workdir] <c> sh -c`와 `ExecCombined`을 쓰고, 0이 아닌 종료는 오류 문장에 출력과 함께 온다. `container_stop`은 `stop <c>`다.
  - 요구사항 FR-1~9와 AC-1~8이 WO Task 1~6으로 모두 이어진다.
  - 이슈에 없는 `pull`·`name_prefix` 인자는 근거가 있다. 이슈가 "pull 동작을 정한다"고 했고, 시험용 이름 `omcp-verify-…`를 쓰라고 했다.
- 전체 확인 명령 통과(48a780d, 문서만 바뀜).

## 메모 (반려 아님)

- M1. `tools/schema_test.go`의 `TestProtocolVersions_ListTools`에 `17`이 박혀 있다(207–208행). LLD "바꿀 파일"과 WO Task 5에 18로 바꾸라는 말이 없다. 개발팀은 시험이 실패하면 알게 되지만, 한 줄 적어 두면 좋다.
- M2. `--mount`는 CSV로 읽고 첫 줄만 쓴다. 그래서 `container`에 줄바꿈이 있으면 그 뒤의 `,readonly`가 조용히 빠진다(`ro: true`인데 쓰기 가능). 루트 밖으로 나가지는 않는다. 쉼표처럼 `\n`·`\r`도 거절하면 막을 수 있다.
- M3. 허용 루트 비교도 대소문자를 가린다. 적힌 대소문자가 다르면 거절된다(안전한 쪽). R1을 고칠 때 함께 정하면 좋다.
- M4. 루트가 모두 무효(없는 경로, 상대 경로)일 때도 오류가 `ORBSTACK_MCP_MOUNT_ROOTS is not set`이라 원인을 헷갈릴 수 있다. 루트가 `/`면 `r+"/"`가 `//`라서 `/` 자신만 받는다. 둘 다 드문 경우다.
- M5. 시간 초과 때 `kill`은 `WithoutCancel(ctx)`로 부르므로 시간 제한이 없다. daemon이 멈춰 있으면 도구도 멈춘다. 드문 경우다.
- M6. SRS FR-8은 "`host`·`container`에 `,`면 거절"인데 LLD는 `host`의 쉼표를 실제 경로에서만 본다. docker에 넘기는 값 기준이라 효과는 같다.

## 질문
없음.
