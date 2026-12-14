# 설계 검수 3회차 — #37 `container_run`

- 판정: **통과**
- 검증한 커밋: `b1b34df` (2회차 반려 R1' 반영)
- 날짜: 2026-12-14
- 검수 위치: 분리 워크트리 `.claude/worktrees/verify-37-3` (끝나고 지움)
- 반려 횟수: 대소문자 우회 사유는 1·2회차 두 번이었다. 이번에는 같은 사유가 다시 나오지 않아 ESCALATE 없이 판정을 낸다.

## 확인한 것

### R1' 반영: `foldPath`가 APFS가 같게 보는 표기를 모두 막는다

LLD §3의 `foldPath`·`blockedPath`·`checkMount` 1~8단계를 그대로 옮긴 Go 프로그램으로 임시 폴더(APFS, 대소문자 구분 없음)에서 확인했다.

- 검사 단어를 접은 결과는 LLD에 적힌 대로 `.SECRETS`, `RUN/SECRETS`, `DOCKER.SOCK`이다.
- APFS 전수 확인: 막을 단어에 쓰이는 글자(`s e c r t u n d o k .`)마다 파일 `a<글자>b`를 만들었다. 그다음 U+0080~U+10FFFF의 모든 rune `r`(서로게이트 제외)로 `a<r>b`를 열어 보았다. 같은 파일이 열린 rune은 둘뿐이고, 둘 다 `foldPath`로 같은 글자가 된다. `ab`와 같게 열리는 rune, 곧 APFS가 무시하는 글자는 없었다.
  - `ſ`(U+017F) → `s`
  - `K`(U+212A) → `k`
- 마운트 검사 결과(host = `root/<이름>`, 루트 = `EvalSymlinks(root)`). `ls -d`로 보면 APFS에서 아래의 `ſ`·`K` 이름은 실제 `.secrets`, `run/secrets`, `docker.sock`으로 열린다.
  ```
  ".secrets" ".SECRETS" ".ſecrets" "run/ſecrets" "Run/Secrets"
  "docker.ſock" "docker.socK"(U+212A) "Docker.SocK"   → not allowed (4단계)
  "hidden" (→ .secrets 링크)                          → not allowed (6단계)
  "out" (→ 루트 밖 링크)                               → outside
  ```
- 4단계에서 거절되므로 경로가 있는지와 상관없다. WO Task 3의 새 시험은 대소문자를 가리는 볼륨에서도 같은 결과를 낸다.
- 실제 컨테이너는 띄우지 않았다. 새 설계에서는 docker를 부르기 전에 거절하고, 2회차에서 `ſ` 경로가 OrbStack에 실제로 마운트되는 것을 이미 확인했다.

### 완전 접기가 필요 없다는 근거가 맞다

- APFS는 완전 접기도 같게 본다. `ß`, `ẞ`, `ﬆ`, `ﬅ` 이름을 `ss`, `st` 파일로 열 수 있었다.
- 그래도 우회는 생기지 않는다. Python `str.casefold()`(완전 접기)로 모든 rune을 보았다. 여러 글자로 펼쳐지면서 모두 ASCII가 되는 것은 LLD가 적은 `ß·ẞ→ss`, `ﬀ→ff`, `ﬁ→fi`, `ﬂ→fl`, `ﬃ→ffi`, `ﬄ→ffl`, `ﬅ·ﬆ→st`뿐이다.
- `.secrets`, `run/secrets`, `docker.sock`에는 `ss`·`st`·`f`가 없다. 그래서 이런 글자가 든 이름은 막을 이름과 같아질 수 없다.
  - 예: `.secretß`는 `.secretss`가 되어 다른 이름이다.
- 정규화(NFD)로 생기는 다른 길도 없다. 위 전수 확인에서 무시되는 rune이 없었다. 2회차에서 결합 악센트, 전각 문자, 폭 0 문자도 같은 폴더로 열리지 않음을 확인했다.

### 새 오탐 없음

- 모든 비ASCII rune을 `foldPath`로 접어 보았다. 막을 단어의 글자(`S E C R T U N D O K . /`)가 되는 것은 `ſ`, `K` 둘뿐이고, 둘 다 APFS가 실제로 같게 보는 글자다.
- 보통 이름은 그대로 받아들여진다: `ok`, `Secrets`, `my-secrets`, `docker`, `sockets`, `.secret`, `ss`, `st`.
- `.secretsx`는 거절된다. 이것은 1회차부터 있던 "들어 있으면 거절"(SRS FR-8)의 결과다. 이번 수정으로 생긴 것이 아니다.

### 문서끼리 맞다

- HLD 이름 검사 문장, LLD §3 `foldPath`·`blockedPath`, WO Task 3의 시험 4개, WO Task 3 "Change"의 `foldPath`가 서로 맞다.
  - 시험 4개는 `ſ` 3개와 `K` 1개이고, 기대하는 오류 문장은 `is not allowed`다.
- SRS FR-8·AC-5의 "대소문자와 상관없이"는 단순 접기를 포함하는 말로 읽혀 어긋나지 않는다.
- 도구 이름, 인자 JSON 이름, 필수 여부, 오류 문구는 바뀌지 않았다. 요청 밖의 인자나 검사를 더하지 않았다(`foldPath`는 기존 이름 검사의 기준만 바꾼다).
- 전체 확인 명령 통과(`b1b34df`, 문서만 바뀜).

## 메모 (반려 아님)

- 개발 때 `tools/container_run.go`에 `unicode` import가 필요하다. LLD 코드 블록에 드러나 있어 따로 적지 않아도 된다.

## 질문
없음.
