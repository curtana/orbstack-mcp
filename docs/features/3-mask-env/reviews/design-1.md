# 설계 검수 1회차 — #3 container_inspect 환경 변수 값 가리기

- 판정: **통과**
- 검수한 커밋: `e3306ab` (feature/3-mask-env)
- 날짜: 2026-11-28
- 검수 대상: `docs/features/3-mask-env/` SRS · HLD · LLD · WORK_ORDER · QUESTIONS
- 대조한 것: 이슈 #3 본문·댓글(사용자 결정 (나)), `tools/container_inspect.go`·`tools/container_inspect_test.go`, `tools/schema_test.go`, `README.md`, `CLAUDE.md`

## 설계 검수 항목

| 항목 | 결과 |
|---|---|
| 요구사항 → 작업지시서 | FR-1·FR-3 → Task 2, FR-2 → Task 1, FR-4 → Task 3, FR-5 → 머리말의 "건드리지 않을 것", FR-6·AC-4 → Task 4(`schema_test.go` 그대로), 비기능(물러서지 않기) → Task 3, 설명·문서(AC-5) → Task 4, 검증 함수 → Task 5. 빠진 것 없음 |
| 받아들이는 조건을 시험할 수 있나 | AC-1~AC-4는 Mock(`inspect mycontainer`, 픽스처 `inspectJSON`)과 `connectTestClient`로 시험된다. 부정 단언 문자열(`1.25.0`, `hello`, `/usr/local/sbin`)은 픽스처에서 `Config.Env`에만 있어 다른 필드 때문에 잘못 걸리지 않는다 |
| 이름·시그니처·필수 여부 일치 | 인자 `show_env_values`(bool, `omitempty`, 선택), Go 필드 `ShowEnvValues`, `formatEnvSection(data, showValues)`, `formatAllSection(inspectData, showValues)`, `maskEnvEntry`·`maskEnvList`·`envMask`, 오류 문장 `failed to format inspect JSON: %w`, 도구 설명이 SRS·HLD·LLD·WORK_ORDER에서 같다. `required`는 `["container"]` 그대로 |
| 범위를 넘는 것 | 없다. 이름 패턴 가리기((다))는 "버린 방식"·"범위 밖"으로만 나오고 설계에 없다. 안내 줄·추가 검사도 넣지 않았다 |
| 지금 코드 구조와 맞나 | args → `handleContainerInspect` → `registerContainerInspect`, `docker.Executor.Exec`(`inspect <container>`) 그대로. `docker/`·`main.go`·`register.go`·다른 도구 변경 없음 |
| 기본 출력에서 값이 새는가 | 새지 않는다(아래 확인 3). 기본 `section`(`all`, #1)과 `env` 모두 가린다 |
| QUESTIONS.md 1 | SRS "범위 밖" 첫 항목에 명령줄(`Path`·`Args`·`Config.Cmd`·`Config.Entrypoint`)·`Config.Labels`·`Config.Healthcheck`가 `all`에 그대로 나온다는 것과 그 이유가 분명히 적혀 있고, HLD·QUESTIONS와 어긋나지 않는다. 결정 자체는 사용자 몫이라 판단하지 않았다 |

## 직접 확인한 것

1. **값이 나오는 곳은 `Config.Env`뿐** — 일회용 컨테이너 `omcp-verify-3-d`(`docker run -d --rm --pull never … -e FOO=<값> -e EMPTYV= -e NOEQ alpine:latest sleep 60`)를 `docker inspect`해 모든 문자열 필드에서 넣은 이름·값을 찾았다. 걸린 곳은 `Config.Env[0..2]`뿐이고, `Config.Env`는 `FOO=<값>`, `EMPTYV=`, `NOEQ`, `PATH=…`였다. `=` 없는 항목이 실제로 나온다는 HLD 주장도 맞다. 확인 뒤 바로 지웠다(`docker rm -f`, 남은 `omcp-verify-3-*` 없음). 사용자 컨테이너는 보지 않았다.
2. **jsonschema-go v0.4.2 규칙** — 모듈 캐시 `jsonschema/infer.go`: `disallowedPrefixRegexp = regexp.MustCompile("^[^ \t\n]*=")`, 걸리면 `tag must not begin with 'WORD=': …` 오류. 임시 폴더에서 LLD §1 구조체로 `jsonschema.For`를 돌리니 오류 없이 `show_env_values`(boolean)가 생기고 `required`는 `["container"]`였다. 설명을 `KEY=*** …`로 시작하게 바꾼 구조체는 위 오류로 실패했다. 설계팀 주장이 맞다.
3. **`all` 경로** — 지금 코드는 `formatAllSection(out)`이 다시 파싱하다 실패하면 원래 JSON을 그대로 돌려준다. LLD §4는 핸들러가 파싱한 `inspectData`를 받고 직렬화 실패 때 오류를 돌려주므로 값이 실린 원문으로 물러설 길이 없다(핸들러의 첫 파싱 실패는 지금도 오류). LLD 방식을 임시 폴더에서 그대로 짜 보니 가린 결과에 값 문자열이 없었고, `showValues: true`일 때 출력은 지금 `any` 경로와 바이트 단위로 같았다(키 순서·들여쓰기·HTML 이스케이프 포함). 모든 원소의 `Config.Env`를 가리므로 기본 `section`(빈 값 → `all`)도 가려진다.
4. **가리기 규칙** — `strings.Cut` 방식: `K=V`→`K=***`, `K=`→`K=***`, `K=a=b`→`K=***`, `NOEQ`→`NOEQ`. SRS FR-2·LLD §2 표와 같다.

임시 폴더(scratchpad 아래 `omcp-verify-3-*`)는 확인 뒤 지웠다.

## 메모 (반려 아님)
- 직렬화 실패 오류 분기(§4)는 정상 입력으로는 일어나지 않아 테스트가 없다. 코드 검증 때 원문으로 물러서는 분기가 남지 않았는지 눈으로 본다.
- `=`로 시작하는 항목(`=x`)은 `=***`가 된다. Docker가 만들지 않는 모양이라 그대로 두어도 된다.
- `maskEnvList`는 시그니처와 주석만 있다. "복사본, 문자열은 가리고 나머지는 그대로"로 충분히 정해져 있다.
- `-e NOEQ`는 호스트에 그 변수가 있으면 CLI가 `NOEQ=<호스트 값>`으로 채우므로 그때는 가려진다. 지금 규칙으로 맞게 처리된다.
