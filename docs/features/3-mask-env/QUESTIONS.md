# QUESTIONS — #3

## 1. `all`의 명령줄·라벨은 그대로 — 사용자 결정 필요
- 누가 · 언제: 설계팀, 2026-11-28
- 내용: 이번 결정((나))은 환경 변수 값에 대한 것이라 `Config.Env`만 가린다. `section: all`에는 명령줄(`Path`, `Args`, `Config.Cmd`, `Config.Entrypoint`), `Config.Labels`, `Config.Healthcheck`도 그대로 나온다. 사용자가 `sh -c "TOKEN=… app"`처럼 명령줄이나 라벨에 비밀을 넣었다면 그 값은 실린다. 일회용 컨테이너 확인에서 `-e`로 넣은 값은 `Config.Env` 말고는 나오지 않았다(HLD "docker inspect 확인").
- 선택지:
  - (가) 그대로 둔다. 환경 변수만 가린다. **설계는 이것으로 썼다.**
  - (나) 따로 이슈로 다룬다(무엇을 어떻게 가릴지 다시 정함).
- 답: (가) `all`의 명령줄·라벨·healthcheck는 그대로 두고 환경 변수 값만 가린다. (사용자 결정, PM 전달, 2026-11-28)
