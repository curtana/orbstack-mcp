# VERIFY — #38 `build` 옵션

## 실행
- `verify/38_check.sh` — compose_up·compose_down·compose_service 핸들러 테스트와 `TestToolsList_Required`를 돌린다. 통과 0, 실패 0 아님.
- 전체 확인: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`

## 살펴볼 조건 (SRS AC-1~AC-6)
- `--build`는 `build: true`일 때만 붙는다. `compose_up`은 `up -d` 뒤·서비스 이름 앞(`TestHandleComposeUp_Build`, `_BuildWithServices`).
- `compose_service`는 `action: up`일 때만 `up -d --no-deps --build <svc>`(`TestHandleComposeService_UpBuild`). `stop`·`restart`는 `build: true`여도 인자가 그대로다(`_BuildIgnoredForStopRestart`).
- 빌드 실패는 `compose up failed: …`와 docker 출력을 담은 오류다(`TestHandleComposeUp_BuildFails`).
- 기존 테스트의 mock 키는 그대로다. 한 번 확인함: 설계 커밋(b5f87e9) 대비 `*_test.go`에서 지운 줄 0, `docker/`·`main.go`·`go.mod`·`tools/register.go`·`tools/schema_test.go` 변경 없음.
- 문서: README `compose_up`·`compose_service` 설명 칸과 인자 표, `CLAUDE.md` "OrbStack and per-service control" 줄이 LLD §6과 코드에 맞는다.
- 실제 Docker 확인은 하지 않았다(검증팀 몫).

## 설계와 다르게 한 곳
- `build` 필드의 jsonschema 설명 끝 기본값 표기를 LLD의 `Default: false`에서 기존 필드와 같은 `(default: false)`로 바꿨다(검수 메모, PM 지시). LLD §1 문구도 같이 고쳤다.
- `TestHandleComposeUp_Build`의 탐색 mock은 새로 쓰지 않고 `newComposeServiceMock()`(같은 ps·inspect 키)을 썼다. 마지막 호출 확인은 기존 `lastCall` 헬퍼를 썼다.
