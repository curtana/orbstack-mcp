# QUESTIONS — #2

## 1. `compose_down`에는 `working_dir`를 넣지 않음 — 사용자 결정 필요
- 누가 · 언제: 설계팀, 2026-11-28
- 내용: 이 버그는 `compose_up`의 문제라 `compose_up`에만 `working_dir`를 더했다. `compose_down`은 컨테이너가 없으면 지금처럼 `no containers found`로 실패한다(문장의 할 수 없는 안내만 뺌). 컨테이너가 없어도 남은 볼륨·네트워크를 `compose_down`으로 지우고 싶을 수는 있다.
- 선택지:
  - (가) 넣지 않는다. 최소 수정. 넓은 조작 기능 검토 때 함께 본다. **설계는 이것으로 썼다.**
  - (나) 대칭으로 `compose_down`에도 `working_dir`를 넣는다. `handleComposeDown`에 같은 분기 하나와 테스트 하나가 늘어난다.
- 답: (가) `compose_down`에는 `working_dir`를 두지 않는다. 나중 제어 기능 검토에서 다시 본다. (사용자 결정, PM 전달, 2026-11-28)
