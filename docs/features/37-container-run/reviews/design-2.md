# 설계 검수 2회차 — #37 `container_run`

- 판정: **반려** (1건)
- 검증한 커밋: `7b745a6` (1회차 반려 반영)
- 날짜: 2026-12-14
- 검수 위치: 분리 워크트리 `.claude/worktrees/verify-37-2` (끝나고 지움)
- 반려 횟수: 대소문자 우회 사유로 2번째(1회차 R1). 3번째가 아니므로 판정을 낸다.

## 반려

### R1'. `ToLower`만으로는 유니코드 대소문자 우회가 남는다: `ſ`(U+017F)로 `.secrets`가 마운트된다 (LLD §3 `blockedPath`)

- 기준: 요청한 기능이 동작하지 않는다(이슈 "안전 조건": `.secrets`·`run/secrets`·docker.sock 거절). 비밀이 샐 수 있다(마운트한 `.secrets` 안의 파일을 컨테이너가 읽으면 출력이 LLM으로 간다).
- 사유: APFS(대소문자 구분 없음)는 유니코드 대소문자 접기(case folding)로 이름을 비교한다. 그래서 `ſ`(LATIN SMALL LETTER LONG S)는 `s`와 같은 이름이 된다. 그런데 `strings.ToLower('ſ')`는 `ſ` 그대로다(이미 소문자). 그래서 `root/.ſecrets`는 4단계와 6단계를 모두 통과한다. `EvalSymlinks`는 적힌 대로 돌려주므로 7단계도 통과한다. 그 결과 docker에 `source=<root>/.ſecrets`가 넘어가고, OrbStack은 실제 `.secrets` 폴더를 마운트한다. `run/ſecrets`, `docker.ſock`도 같다.
  - `K`(KELVIN SIGN, U+212A)는 `ToLower`가 `k`로 바꾸므로 막힌다.
- 재현 (Docker 없이, LLD §3 `checkMount`·`blockedPath`를 그대로 옮긴 Go 프로그램):
  ```
  mkdir -p $S/root/.secrets $S/root/run/secrets && touch $S/root/docker.sock
  ls -d $S/root/.ſecrets            # 성공 (APFS가 같은 폴더로 본다)
  # host = root + "/" + 이름, container = /data, 루트 = EvalSymlinks(root)
  ".SECRETS"      not allowed(clean)
  "Run/Secrets"   not allowed(clean)
  "Docker.Sock"   not allowed(clean)
  ".ſecrets"      ACCEPTED source=<root>/.ſecrets
  "run/ſecrets"   ACCEPTED source=<root>/run/ſecrets
  "docker.ſock"   ACCEPTED source=<root>/docker.ſock
  ```
  실제로 마운트되는지는 일회용 컨테이너로 확인했다. `$S/root/.secrets/marker.txt`에는 비밀이 아닌 시험 문자열을 넣었다.
  ```
  docker run --rm --name omcp-verify-37-fold --pull never --network none \
    --mount "type=bind,source=$S/root/.ſecrets,target=/data,readonly" alpine:3.20 cat /data/marker.txt
  → dummy-not-secret (exit 0)
  ```
  컨테이너는 `--rm`으로 지워졌고, 남은 `omcp-verify-37-*`는 없다.
- 기대: `ſ`처럼 접으면 ASCII 글자가 되는 문자도 거절한다. 다른 검사는 더하지 않는다.
  - 예: `lp := strings.ToLower(strings.ToUpper(p))`. `ToUpper('ſ')`는 `S`이므로 `.ſecrets`가 `.secrets`가 된다. `docKer.sock`(U+212A)는 `docker.sock`이 된다. `.SECRETS`, `Run/Secrets`, `Docker.Sock`도 그대로 막힌다(확인함).
  - 고칠 곳: LLD §3 `blockedPath` 한 줄과 그 아래 "까닭" 문장, WO Task 3 `TestHandleContainerRun_Rejects`에 host `root/.ſecrets` → `is not allowed` 한 줄. SRS·HLD·README·CLAUDE.md의 "대소문자 무시(any letter case)" 문구는 그대로 두어도 된다.

## 확인한 것 (문제 없음)

- **1회차 R1(ASCII 대소문자)은 막힌다**: 위 표처럼 `.SECRETS`, `Run/Secrets`, `Docker.Sock`이 4단계에서 거절된다. 존재 여부를 보기 전이라 대소문자를 가리는 볼륨에서도 시험이 같은 결과를 낸다.
- **다른 표기로는 못 지나간다**: APFS에서 `ls -d`로 확인했다. 다음 이름은 `.secrets`와 같은 폴더로 열리지 않았다.
  - 폭 0 문자(U+200D), soft hyphen(U+00AD)
  - 전각 문자(`．`, `ｓ`)
  - 키릴 `е`
  - 결합 악센트(`e` + U+0301)
  - APFS는 정규화(NFD)까지만 같게 보고 호환 정규화(NFKD)는 하지 않는다. 남는 것은 위 `ſ`뿐이다.
- **M2 반영(쉼표·줄바꿈)**
  - LLD 2단계가 `host`·`container`의 `,`·`\r`·`\n`을 docker를 부르기 전에 거절한다. 6단계는 실제 경로를 다시 본다. SRS FR-8, HLD, 도구 설명, README, CLAUDE.md 문구와 맞는다.
  - WO 시험의 기대 문자열 `must not contain ","`는 새 오류 `mount paths must not contain "," or line breaks`에 들어 있다. 그래서 쉼표 시험은 그대로 통과하고, 줄바꿈 시험은 전체 문장을 기대한다. 어긋남이 없다.
  - 큰따옴표가 든 경로는 docker가 `bare " in non-quoted-field`로 125를 내고 끝난다(컨테이너 안 만듦). 우회가 아니라 실패라서 더 막을 필요 없다.
- **M1 반영**: LLD "바꿀 파일" 표와 WO Task 5에 `TestProtocolVersions_ListTools` 17 → 18이 들어 있다. 지금 `tools/schema_test.go` 207–208행과 맞는다.
- **M3 반영**: 허용 루트 비교를 대소문자를 가리는 채로 둔 근거가 LLD §3 끝과 HLD에 있다. 어긋나면 거절하는 쪽이라 반려 사유가 아니다.
- **M6 반영**: 2단계가 `host`도 보므로 SRS FR-8 문구와 맞는다.
- 도구 이름, 인자 JSON 이름, 필수 여부는 이번 수정에서 바뀌지 않았다. 요청 밖의 인자나 검사도 더하지 않았다(줄바꿈 거절은 1회차 메모 M2의 `readonly`가 빠지는 문제를 막는 최소한이다).
- 전체 확인 명령 통과(`7b745a6`, 문서만 바뀜).

## 메모 (반려 아님)

- M4·M5(1회차)는 PM 지시로 그대로 둔다. 다시 적지 않는다.

## 질문
없음.
