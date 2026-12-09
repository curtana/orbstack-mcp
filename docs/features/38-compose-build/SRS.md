# SRS — #38 compose_up·compose_service에 `build`(--build) 옵션

## 목적
`compose_up`은 `up -d`만 실행해서, Dockerfile·의존성이 바뀐 프로젝트를 다시 띄워도 예전 이미지로 뜬다. AI 클라이언트가 이미지를 다시 빌드하고 띄우게 한다.

AI 클라이언트가 이 도구로 하는 일: **조작**(Compose 프로젝트·서비스의 이미지를 빌드하고 컨테이너를 다시 만든다). 조회·디버깅 기능은 늘지 않는다.

## 기능 요구
- FR-1 `compose_up`에 선택 인자 `build`(boolean, 기본 false)를 둔다. true면 `docker compose --project-directory <dir> -p <project> up -d --build [services...]`를 실행한다.
- FR-2 `compose_service`에 선택 인자 `build`(boolean, 기본 false)를 둔다. `action: up`이고 true면 `... up -d --no-deps --build <service>`를 실행한다.
- FR-3 `build`가 false이거나 빠지면 두 도구 모두 지금과 같은 docker 인자를 실행한다.
- FR-4 `compose_service`에서 `action`이 `stop`·`restart`이면 `build`는 무시한다(인자에 `--build`를 붙이지 않고 오류도 내지 않는다). 스키마 설명에 "up에만 쓰인다"고 적는다. 근거는 HLD.
- FR-5 빌드 실패는 지금 오류 경로 그대로 돌려준다(`compose_up`: `compose up failed: …`, `compose_service`: `compose up failed: …`, 둘 다 docker 출력 포함).

## 비기능 요구
- 새 시간 제한·재시도·사전 확인을 넣지 않는다. 명령은 요청이 취소되기 전까지 끝날 때까지 실행된다(LLD §4).
- 결과 텍스트에 빌드 출력이 담긴다. 빌드 로그에는 Dockerfile의 명령과 빌드 인자 값이 보일 수 있다. 이 출력은 LLM(과 그 제공사)으로 간다. 지금 `compose up` 출력도 그대로 돌려주고 있고, 빌드 인자에 비밀을 넣는 것은 프로젝트 쪽 선택이므로 이번에는 거르지 않는다. 다르게 다룰지는 사용자 결정(QUESTIONS Q1).

## 범위 밖 (사용자 결정 2026-12-09)
- 빌드만 하는 `compose_build` 도구, `--no-cache`, `--pull`.
- 다른 도구의 동작 변경, 시간 제한 장치.

## 받아들이는 조건
- AC-1 `compose_up`에 `build: true`면 마지막 호출 인자가 `compose --project-directory <dir> -p <project> up -d --build`(서비스를 주면 그 뒤에 서비스)이다.
- AC-2 `compose_service`에 `action: up, build: true`면 `compose --project-directory <dir> -p <project> up -d --no-deps --build <service>`이다.
- AC-3 `compose_service`에 `action: stop`·`restart`와 `build: true`면 지금과 같은 인자(`stop <service>`, `restart --no-deps <service>`)이고 오류가 없다.
- AC-4 기존 `TestHandleComposeUp_*`·`TestHandleComposeService_*`·`TestToolsList_Required`가 고치지 않고 통과한다(`build`는 required에 들지 않는다).
- AC-5 README 도구 표·인자 표, CLAUDE.md의 compose_service 인자 문구가 코드와 맞는다.
- AC-6 전체 확인 명령이 통과한다.
