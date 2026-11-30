# 설계 검수 2회차 — #15 OrbStack 제어 도구 추가

- 판정: **통과**
- 검수한 커밋: `494c0e2` (feature/15-orbstack-control)
- 날짜: 2026-12-01
- 검수 대상: 1회차(`eeb22a5`, `design-1.md`) 이후 바뀐 SRS · LLD · WORK_ORDER · QUESTIONS (`git diff eeb22a5 494c0e2`). HLD는 바뀌지 않았다.
- 상태를 바꾸는 명령은 실행하지 않았다(문서 대조만).

## 1회차 반려 R1 — 해결됨
- LLD §5 Description 끝에 `up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.`가 들어갔다.
- WORK_ORDER Task 5 Change에 같은 문장이 글자 그대로 있다(`grep -c`로 두 문서 모두 1건).
- SRS FR-C6에도 같은 요구가 들어갔다. LLD §8 README `compose_service` 행에도 같은 뜻의 짧은 문장이 있다.
- QUESTIONS 3 답("도구 설명에 적는다")과 이제 맞는다.

## 이번 변경으로 새로 어긋난 곳 — 없음
| 변경 | 확인 |
|---|---|
| SRS FR-C6 추가 | WORK_ORDER Task 5(Description 문장)로 이어진다. 테스트를 더 요구하지 않는다(범위 안) |
| SRS "열린 질문" 결정됨, 답 (가) 3건 | QUESTIONS.md 답과 같다 |
| 검증 이미지 `alpine:3.20`(사전 pull, `--pull never`, compose는 `pull_policy: never`) | SRS 비기능 요구, WORK_ORDER 머리말·Task 8이 서로 같다. `alpine:latest`가 남은 곳 없음. 일회용 이름 `omcp-verify-15-c`·`omcp-verify-15`, 끝난 뒤 지우기는 그대로다. 사용자 앱 이미지·컨테이너·프로젝트를 쓰지 않는다 |
| WORK_ORDER 머리말 "Tasks 2 and 6" | `schema_test.go`를 바꾸는 Task(2: 헬퍼, 6: 기대 표·새 테스트)와 맞는다 |
| QUESTIONS.md 설계 변경 기록 | 위 변경과 내용이 같다 |

1회차 표의 나머지 항목(범위, 요청 밖 컨테이너, 기존 규칙, 코드 구조, `orbctl` 없는 환경, 비밀, 문서 갱신, WORK_ORDER만으로 구현 가능)은 이번 변경과 상관없어 결과가 그대로다.

## 메모 (반려 아님)
- 코드 검증 전에 `docker pull alpine:3.20`이 필요하다(이미지 추가만 하고 컨테이너·볼륨은 바꾸지 않는다). 받는 때는 PM이 정한다.
