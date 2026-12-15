# QUESTIONS — #50

## Q1 (설계팀 → PM, 2026-12-16) 비밀을 `env`로 넘기는 쓰임 — 사용자 결정 필요(확인만)
- 내용: `env` 값은 AI 클라이언트가 도구 호출에 쓴 값이라 LLM(과 그 제공사)을 이미 거친다. 서버는 결과에 값을 다시 싣지 않지만, docker compose 출력(컨테이너 이름, 경고·오류 문구)에 치환된 값이 보일 수 있고 그대로 돌려준다(SRS 비기능). 이번 요청의 값(계좌 이름·포트)은 비밀이 아니다.
- 추천안: 지금 설계대로 둔다. 스키마 설명에 "do not put secrets here"를 적고(`container_run`의 `env`와 같음), 비밀은 프로젝트의 `.env`·secrets처럼 docker compose가 직접 읽는 쪽에 둔다.
- 다른 안: compose 출력에서 `env` 값을 가린다(출력 거르기라 원칙상 권하지 않음).
- 답 (PM, 2026-12-16): 추천안대로 한다. `container_run`의 `env`와 같은 방식이고 이번 요청 값은 비밀이 아니므로 PM이 정한다(사용자에게 위임받은 일상 설계 결정). 출력은 거르지 않는다.

## 설계팀이 정한 것 (PM 확인용, 질문 아님)
PM이 물은 1~5에 대한 결정. 근거는 HLD "확인한 사실"·"고른 방식"·"버린 방식".
1. 환경 전달: `Executor`에 `ExecCombinedEnv(ctx, env, args...)` 하나를 더한다. `CLI`는 `os.Environ()` 위에 덧붙이고, `ExecCombined`는 이것을 nil로 부른다. Mock은 기존 `On` 키를 쓰고 `Envs()`로 env를 단언한다. ctx에 싣는 방식은 버렸다.
2. `-f` 상대 경로: 실제로 프로세스 현재 폴더 기준임을 확인했다. 서버가 작업 폴더와 `filepath.Join`으로 합친다. 절대 경로는 그대로, `..`·작업 폴더 밖은 막지 않는다.
3. `config_files` 라벨: 쓰지 않는다. 파일 없이도 down·stop·restart는 프로젝트 이름으로 동작함을 확인했다. up은 같은 `files`·`env`를 줘야 하며(env는 라벨로 알 수 없음) 도구 설명에 적는다.
4. env 이름: 빈 이름과 `=` 포함만 오류(`container_run`과 같은 검사). 값은 결과에 넣지 않는다.
5. 문서: README 도구 표 3칸과 인자 표 3줄, `CLAUDE.md`의 `docker/` 문단과 "Compose project discovery" 줄(LLD §8).
