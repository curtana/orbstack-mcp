# HLD — #38 `build` 옵션

## 구성 요소
| 층 | 바뀌는 것 |
|---|---|
| `tools/compose_up_down.go` | `composeUpArgs.Build`, `handleComposeUp`가 `--build`를 붙임, 도구 설명 한 줄 |
| `tools/compose_service.go` | `composeServiceArgs.Build`, `handleComposeService`의 `up` 분기가 `--build`를 붙임, 도구 설명 한 줄 |
| `docker/` | 바뀌지 않는다. 지금처럼 `Executor.ExecCombined`로 `docker compose …`를 실행한다 |
| `main.go`, `tools/register.go` | 바뀌지 않는다 (도구 수 17 그대로) |

도구 경계: `tools/`는 인자를 읽어 docker 인자 배열을 만들고 결과 문자열을 만든다. `docker/`는 받은 배열을 그대로 `docker` CLI로 실행한다. 셸을 거치지 않는다.

## 데이터 흐름
```
AI 클라이언트 → compose_up {project, services?, working_dir?, build?}
  → handleComposeUp: working_dir 또는 discoverWorkDir(ps → inspect)
  → ExecCombined("compose","--project-directory",dir,"-p",project,"up","-d"[,"--build"],services...)
  → "Compose project %q started (workdir: …)\n" + 빌드·기동 출력(stdout+stderr)

AI 클라이언트 → compose_service {project, service, action, working_dir?, build?}
  → action=up:      "up","-d","--no-deps"[,"--build"],service
  → action=stop/restart: 지금과 같음 (build 무시)
  → ExecCombined(...) → "Compose service … : up done (workdir: …)\n" + 출력
```

## 고른 방식
- **bool 인자 하나를 기존 도구에 더한다.** 요청 그대로이고, 기존 호출(빌드 없음)은 인자가 그대로라 동작이 안 바뀐다.
- **`--build`는 `up -d`(서비스는 `--no-deps`) 뒤, 서비스 이름 앞에 둔다.** 이슈 본문의 명령 모양(`up -d --build`, `up -d --no-deps --build <service>`)과 같다. 옵션이 위치 인자보다 앞이라 docker compose가 그대로 받는다.
- **`compose_service`에서 stop·restart와 함께 온 `build`는 무시한다.**
  - TEAMS.md 원칙은 차단·사전 확인을 덧붙이지 말라고 한다. 오류로 막는 것은 새 검사 하나를 더하는 일이다.
  - 무시해도 아무것도 바뀌지 않는다(빌드도 컨테이너 변경도 없음). 요청 밖의 대상을 바꾸지 않는다.
  - 결과 텍스트가 `stop done`/`restart done`이라 빌드했다고 말하지 않는다. 스키마 설명에 "up에만 쓰인다"고 적어 LLM이 알 수 있다.

## 버린 방식
- **stop·restart + build를 오류로 돌려준다**: 검사를 하나 더 만든다(원칙 위반). 얻는 것은 LLM의 잘못된 인자를 알려 주는 것뿐인데, 설명 문구로 충분하다.
- **restart + build를 `up -d --no-deps --build --force-recreate`로 바꾼다**: 요청 밖 동작이다.
- **`compose_build` 도구, `--no-cache`, `--pull`**: 사용자가 범위 밖으로 정했다(2026-12-09).
- **빌드용 시간 제한·진행 표시**: 원칙상 넣지 않는다. 지금 동작은 LLD §4에 사실로만 적는다.
