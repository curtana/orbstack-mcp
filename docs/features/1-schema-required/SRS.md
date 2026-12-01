# SRS — #1 도구 스키마의 필수 필드가 설명과 다르다

## 목적
`tools/list`가 알려 주는 필수(`required`) 인자를 각 인자의 설명과 맞춘다. AI 클라이언트는 이 스키마를 보고 도구를 부른다. 지금은 선택이어야 할 인자를 빼면 SDK가 호출을 거절하고, 필수 인자를 빈 문자열로 주면 docker가 엉뚱한 인자로 불린다.

AI 클라이언트가 하게 되는 일: 바뀌지 않는다(조회 `container_stats`·`container_inspect`, 조작 `restart_service`·`container_exec`·`compose_up`·`compose_down`, 디버깅 `log_diff`·`compose_logs`). 인자를 빼거나 비웠을 때의 응답만 바뀐다.

## 현재 상태 (2026-11-28, 코드와 SDK로 확인)
13개 도구의 args 구조체를 모두 봤다. 생성된 스키마의 `required`는 다음과 같다(in-memory 서버의 `tools/list`로 확인).

| 도구 | 지금 `required` | 설명과 맞나 | 핸들러가 빈 값 검사 |
|---|---|---|---|
| `container_stats` | `container` | 아니다("if empty returns all containers") | 해당 없음(비면 전체) |
| `container_inspect` | `container`, `section` | `section`이 아니다("default: all") | `container` 함 |
| `restart_service` | `container` | 맞다 | 안 함 |
| `container_exec` | `container`, `command` | 맞다 | 안 함 |
| `log_diff` | `container`, `period1_start`, `period1_end`, `period2_start`, `period2_end` | 맞다 | 안 함 |
| `compose_logs` | `project` | 맞다 | 안 함 |
| `compose_up` | `project` | 맞다 | 안 함 |
| `compose_down` | `project` | 맞다 | 안 함 |
| `get_logs` | `container` | 맞다 | 함 |
| `search_logs` | `container`, `pattern` | 맞다 | 함 |
| `container_health` | `container` | 맞다 | 함 |
| `list_containers` | 없음 | 맞다 | 해당 없음 |
| `container_events` | 없음 | 맞다 | 해당 없음 |

SDK 동작(go-sdk v1.3.1, 자세한 위치는 HLD):
- 필수 인자가 **없으면** 핸들러 전에 SDK가 거절한다. 응답은 `CallToolResult`가 아니라 JSON-RPC 오류(`-32602 invalid params`)이고, 메시지에 빠진 이름이 나온다. 예: `validating "arguments": validating root: required: missing properties: ["container"]`. → **#8(go-sdk v1.8.0)부터**: SDK가 키 없음도 `CallToolResult{IsError: true}`로 돌려준다. 텍스트는 `validating "arguments": validating root: required: missing properties: [...]`(앞머리 `invalid params: ` 없음). 자세한 것은 `docs/features/8-sdk-upgrade/`.
- 필수 인자가 **빈 문자열 `""`**이면 SDK는 통과시킨다(`required`는 키가 있는지만 본다). 그래서 핸들러가 검사해야 한다.

## 기능 요구
- FR-1 `container_stats.container`는 선택이다. `required`에 없고, 빼고 부르면 모든 실행 중 컨테이너의 통계를 돌려준다(지금 핸들러 동작 그대로).
- FR-2 `container_inspect.section`은 선택이다. `required`에 없고, 빼고 부르면 `all`로 동작한다(지금 핸들러 동작 그대로). `container`는 필수로 둔다.
- FR-3 아래 필수 인자가 `""`이면 docker를 부르지 않고 `IsError: true`와 빠진 인자 이름을 담은 문장을 돌려준다.
  - `restart_service.container`
  - `container_exec.container`, `container_exec.command`
  - `log_diff.container`, `period1_start`, `period1_end`, `period2_start`, `period2_end`
  - `compose_logs.project`, `compose_up.project`, `compose_down.project`
- FR-4 그 밖의 도구 스키마는 바꾸지 않는다.

## 비기능 요구
- 도구 이름·설명·출력 형식은 그대로 둔다. 바뀌는 것은 위 두 필드의 `required`와 빈 값 응답뿐이다.
- 비밀: 이 변경은 출력 내용을 바꾸지 않는다. 다만 `container_inspect`를 `section` 없이 부르기 쉬워지고, 그 기본값 `all`은 환경 변수 값을 그대로 출력한다. 이 문제는 HANDOFF에 따로 올라 있는 사용자 결정이며 이 이슈에서 다루지 않는다(QUESTIONS.md 2).

## 범위 밖
- 필수 인자가 아예 없을 때의 응답 형식(SDK의 JSON-RPC 오류)은 바꾸지 않는다(QUESTIONS.md 1).
- 공백만 있는 값(`"  "`), 잘못된 `section` 값, 기간 형식 검사.
- `restart_service` 설명("all containers in a Compose service")과 실제 동작(컨테이너 하나)이 다른 점. 필수/선택 문제가 아니므로 메모로만 남긴다.
- README·`CLAUDE.md`의 "12 tools"(실제 13개). 이 변경과 상관없고, HANDOFF대로 첫 릴리스 0단계에서 맞춘다.

## 받아들이는 조건
- AC-1 `tools/list`에서 `container_stats`의 `required`가 없고, `container_inspect`의 `required`가 `["container"]`다. 나머지 11개 도구의 `required`는 위 표와 같다.
- AC-2 `container_stats`를 인자 없이, `container_inspect`를 `{"container":"x"}`로 부르면 오류 없이 설명대로 동작한다.
- AC-3 FR-3의 각 인자를 `""`로 주면 결과가 `IsError: true`이고 문장에 그 인자 이름이 있으며, docker가 한 번도 불리지 않는다(`mock.Calls()`가 비어 있음).
- AC-4 전체 확인 명령이 통과한다.
