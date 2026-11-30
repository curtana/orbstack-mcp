# QUESTIONS — #15

세 질문 모두 SRS "열린 질문"에 선택지와 까닭이 있다. 설계는 추천안 (가)로 썼다. 답이 (나)이면 설계팀이 SRS·HLD·LLD·WORK_ORDER를 고치고 여기에 바꾼 것을 적는다.

## 1. OrbStack이 꺼져 있을 때 `orbstack_status`가 오류(IsError)를 돌려도 되는가 — 사용자 결정 필요
- 누가 · 언제: 설계팀, 2026-12-01
- 추천: (가) 오류로 둔다. 오류 문장에 `Stopped`·`Starting`이 들어가고 뒤 명령은 부르지 않는다.
- 답: (가) 오류로 둔다. PM 결정(사용자가 일상 설계 판단을 PM에 위임, 2026-12-01). 꺼진 OrbStack을 깨우지 않는 쪽이 안전하고 Executor를 바꾸지 않아도 된다.

## 2. `container_stop`에 대기 시간(`timeout`) 인자를 둘 것인가 — 사용자 결정 필요
- 누가 · 언제: 설계팀, 2026-12-01
- 추천: (가) 두지 않는다(docker 기본 10초).
- 답: (가) timeout 인자를 두지 않는다. PM 결정. docker 기본 10초로 충분하고 필요하면 나중에 omitempty로 더할 수 있다.

## 3. `compose_service`의 `up`·`restart`에 `--no-deps`를 붙여 지정한 서비스만 바꾸는가 — 사용자 결정 필요
- 누가 · 언제: 설계팀, 2026-12-01
- 추천: (가) 붙인다. 기대는 서비스가 멈춰 있으면 `up`한 서비스가 제대로 못 뜰 수 있다.
- 답: (가) --no-deps를 붙인다. PM 결정. 이슈 범위가 "지정한 서비스만 바꾼다"이다. 기대는 서비스가 멈춰 있어 못 뜨는 경우는 도구 설명에 적는다.

## 설계 변경 기록
- 2026-12-01 설계팀(설계 검수 1회차 반려 R1 반영): QUESTIONS 3 답에 따라 `compose_service` 도구 설명 끝에 `up does not start the services it depends on; if they are stopped the service may fail to start, so up them too or use compose_up.`를 더했다(LLD §5, WORK_ORDER Task 5, README 행 LLD §8, SRS FR-C6). SRS "열린 질문"에 답(모두 (가))을 적었다.
- 2026-12-01 설계팀(PM 결정): 실제 확인 이미지를 `alpine:latest`에서 Docker 공식 `alpine:3.20`으로 바꿨다. 검증 전에 `docker pull alpine:3.20`, 실행은 `--pull never`, 사용자 앱 이미지는 쓰지 않는다(SRS 비기능 요구, WORK_ORDER 머리말·Task 8).
