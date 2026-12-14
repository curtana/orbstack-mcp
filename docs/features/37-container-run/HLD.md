# HLD — #37 `container_run`

## 구성 요소
```
MCP 클라이언트 ── container_run ──▶ tools/container_run.go
                                     ├─ 인자 검사 (image, network, env 이름, mounts → 허용 루트)
                                     ├─ docker 인자 배열 만들기
                                     ├─ 기다리기: Executor.ExecResult (ctx + timeout)
                                     │     └─ ctx가 끝나면: Executor.Exec "kill <name>"
                                     └─ 띄워 두기: Executor.Exec "run -d --rm …"
docker/  Executor에 ExecResult 추가 (CLI: exec.CommandContext, Mock: OnResult)
```
- `tools/container_run.go`: 인자 구조체, 핸들러, 등록, 마운트 검사, 출력 자르기. 도구 처리만 한다.
- `docker/`: `Executor`에 `ExecResult`를 더한다. stdout·stderr·종료 코드를 따로 돌려주고, 0이 아닌 종료는 오류로 보지 않는다. docker CLI를 실행하는 일만 한다. `CLI`와 `Mock` 둘 다 구현한다.
- `tools/register.go`: `registerContainerRun(server, exec)` 한 줄.
- `main.go`는 바꾸지 않는다. 허용 루트는 핸들러가 부를 때마다 `os.Getenv`로 읽는다(서버 환경은 시작 때 정해지므로 결과는 같고, 테스트에서 `t.Setenv`로 바꿀 수 있다).

## 데이터 흐름
1. SDK가 JSON 인자를 `containerRunArgs`로 풀고 스키마를 검사한다(`image` 없음 → SDK 오류).
2. 핸들러가 값 검사와 마운트 검사를 한다. 하나라도 걸리면 docker를 부르지 않고 오류.
3. 이름 `<name_prefix>-<8자리 16진수>`를 만든다(`crypto/rand`).
4. 기다리기: `context.WithTimeout(ctx, timeout)`으로 `ExecResult("run", "--rm", …)`.
   - 끝남: 종료 코드 125면 오류(stderr), 아니면 이름·코드·stdout·stderr 텍스트.
   - ctx 끝남(시간 초과·취소): `context.WithoutCancel(ctx)`로 `Exec("kill", name)` 후 오류. 받은 부분 출력을 붙인다.
5. 띄워 두기: `Exec("run", "-d", "--rm", …)` → stdout의 ID를 다듬어 이름과 함께 돌려준다.
6. 이후 클라이언트는 기존 `container_exec`(이름으로), `container_stop`(이름으로)을 쓴다. 이 도구는 그 둘을 부르거나 바꾸지 않는다.

## 고른 방식과 버린 방식
- **종료 코드·stdout·stderr: `Executor.ExecResult` 추가 (고름)**
  - 이슈가 종료 코드와 stdout/stderr를 요구한다. 지금 `Exec`는 0이 아닌 종료를 오류로 바꾸고 출력을 오류 문장 안에 넣으며, `ExecCombined`는 둘을 섞는다.
  - 버림: `ExecCombined` + 오류 문장에서 코드·출력 꺼내기. 문자열을 다시 파싱해야 하고, stdout·stderr를 나눌 수 없다.
  - 버림: 기존 메서드의 동작 바꾸기. 다른 17개 도구가 기대는 동작이 바뀐다.
- **시간 초과 정리: 이름으로 `docker kill` (고름)**
  - ctx로 `docker` CLI 프로세스를 죽여도 컨테이너는 daemon에서 계속 돈다. 그래서 도구가 정한 이름으로 `docker kill`한다. `--rm`이므로 멈추면 지워진다.
  - 이름에 임의 접미사를 붙이므로 사용자 컨테이너와 이름이 겹치지 않는다. 겹치는 이름을 받으면 시간 초과 때 사용자 컨테이너를 죽일 수 있어서, 이름 전체를 받는 `name` 인자 대신 `name_prefix`를 둔다.
  - 버림: SIGTERM을 `docker run`에 보내 `--sig-proxy`로 넘기기. PID 1이 SIGTERM을 무시하면(`sleep`) 끝나지 않는다.
  - 버림: 늘 `-d`로 띄우고 `docker wait`·`docker logs`로 기다리기. 호출이 셋으로 늘고 `--rm`과 로그 읽기 사이에 경쟁이 생긴다.
  - 버림: `--cidfile`로 ID를 받아 kill. 임시 파일이 필요하다.
- **`timeout`은 기다리는 방식만 (고름)**: 띄워 두기는 오래 살게 하려는 것이고 수명은 `command`(예: `sleep 3600`)와 `container_stop`으로 정한다. 기본 60초는 파일 읽기 같은 짧은 시험에 넉넉하고, 첫 pull도 대개 들어간다. 0 이하는 기본값.
- **출력 자르기: 스트림마다 앞 16384바이트 (고름)**: 마운트 시험의 출력은 짧다. 긴 출력이 LLM 맥락을 채우지 않게 이 도구에만 둔다(이슈 요구). 앞부분을 남기는 것은 파일 읽기 결과가 앞에서부터 의미가 있기 때문이다. 자를 때 UTF-8 글자 중간에서 끊지 않는다.
- **`--pull missing` 기본 (고름)**: docker 기본과 같아 처음 쓰는 이미지도 된다. 값을 늘 명시해 Mock 키가 정해진다. 검증은 `pull: never`.
- **마운트는 `--mount type=bind` (고름)**: `-v`는 없는 호스트 경로를 폴더로 만들어 버리고, 경로에 `:`가 있으면 깨진다. `--mount`는 CSV로 읽혀 쉼표로 키를 나누고 첫 줄만 쓰므로 경로의 쉼표와 줄바꿈을 거절한다.
- **허용 목록은 환경 변수 `ORBSTACK_MCP_MOUNT_ROOTS` (고름)**: MCP 클라이언트 설정(`env`)에 넣을 수 있고 설정 파일·플래그를 새로 만들 필요가 없다. 비면 마운트를 모두 거절한다(안전한 기본). `~`는 풀리지 않으므로 절대 경로로 적는다. 절대 경로가 아니거나 실제 경로로 못 바꾸는 항목은 쓰지 않는다.
  - 버림: 인자로 허용 루트 받기. LLM이 스스로 허용 범위를 정하게 된다.
  - 버림: 설정 파일. 새 파일 형식과 위치가 생긴다.
- **경로 검사는 실제 경로 기준 (고름)**: `filepath.EvalSymlinks`가 `..`·심볼릭 링크를 풀어 준다. macOS의 `/tmp`→`/private/tmp`처럼 루트 쪽도 풀어야 비교가 맞다. 이름 검사(`.secrets`, `run/secrets`, `docker.sock`)는 적힌 경로와 실제 경로 둘 다에 하고, 대소문자를 무시한다(유니코드 단순 대소문자 접기라서 `ſ`→`s`, `K`(U+212A)→`k`도 같게 본다. macOS 기본 APFS는 대소문자를 가리지 않고 `EvalSymlinks`는 대소문자를 고치지 않는다. LLD §3 `foldPath`). 허용 루트 비교는 대소문자를 가린다(어긋나면 거절하는 쪽이라 안전하다). docker에는 실제 경로를 넘겨 검사한 것과 마운트하는 것을 맞춘다.
- **`network`는 `none`·`bridge`만 (고름)**: 마운트 시험에는 `none`이면 되고, `bridge`는 패키지 설치 같은 일반 시험용이다. `host`, `container:<id>`(다른 컨테이너 네트워크 공유), 사용자 네트워크(compose 서비스에 닿음)는 요청 밖이라 받지 않는다.
- **`env`는 이름→값 객체 (고름)**: `이름=값` 문자열 배열보다 나누기 규칙이 없다. 인자 순서를 정하려고 이름순으로 넘긴다.
- **종료 코드 125만 오류 (고름)**: docker는 자신이 실패하면 125를 낸다(컨테이너가 돌지 못함). 126·127과 그 밖은 컨테이너 명령의 결과로 둔다. 기존 도구처럼 docker 실패는 `IsError`로 낸다.
