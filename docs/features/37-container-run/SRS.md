# SRS — #37 시험용 일회용 컨테이너 실행 도구 `container_run`

## 목적
이미지로 일회용 시험 컨테이너를 띄우는 도구 하나를 더한다(`docker run --rm`, 17 → 18개). 범위는 사용자 결정(2026-12-14)대로 실행 도구 1개이고 `docker rm` 도구는 만들지 않는다.

요청자 쓰임: 다른 프로젝트의 폴더 마운트 시험.
1. 허용된 호스트 폴더를 마운트해 컨테이너에서 파일을 읽는다.
2. 호스트에서 그 파일을 고치거나 바꾸거나 지운다.
3. 컨테이너에서 다시 읽어 바로 보이는지 본다.

AI 클라이언트가 하게 되는 일: **조작**. 새 컨테이너 하나를 만들어 실행하고(끝나면 `--rm`으로 지워짐), 기다리는 방식이면 그 출력을 **조회**한다. 다른 컨테이너·볼륨·네트워크는 바꾸지 않는다.

## 현재 상태 (v0.6.0 코드, 2026-12-14)
- `docker.Executor`는 `Exec`(stdout, 0이 아닌 종료는 오류)과 `ExecCombined`(stdout+stderr 합침)뿐이다. 종료 코드와 stdout·stderr를 따로 받는 방법이 없다.
- 서버에는 명령 시간 제한이 없다. `ctx`는 SDK가 요청마다 주고, 클라이언트가 취소하면 `exec.CommandContext`가 `docker` 프로세스를 끝낸다(#38 LLD §4).
- 출력 길이 제한은 어느 도구에도 없다. 이 도구에만 둔다.
- 기존 도구로 이어지는 흐름(코드로 확인):
  - `container_exec`: `docker exec [--user U] [--workdir W] <container> sh -c <command>`, `ExecCombined`. 이 도구가 돌려준 이름으로 그대로 부를 수 있다. 이미지에 `sh`가 있어야 한다(`alpine`은 있음). `--user`를 안 주면 `docker run --user`로 정한 사용자로 실행된다(docker 기본 동작). 0이 아닌 종료는 `IsError`와 출력으로 온다(`cat`이 파일을 못 찾을 때 등). `network: none`, `read_only`와 상관없이 동작한다.
  - `container_stop`: `docker stop <container>`(docker 기본 10초). `--rm`으로 띄운 컨테이너는 멈추면 docker가 지운다. `sleep`처럼 SIGTERM을 처리하지 않는 PID 1은 10초 뒤 SIGKILL로 끝나므로 stop이 약 10초 걸린다. 그대로 쓴다.
  - 그래서 띄워 두기 → `container_exec` 여러 번 → `container_stop` 흐름은 기존 두 도구를 고치지 않고 된다.

## 기능 요구
- FR-1 도구 이름 `container_run`. args → `handleContainerRun` → `registerContainerRun` 패턴, 텍스트 결과, 오류는 `IsError`.
- FR-2 인자(LLD §1)
  - `image`(필수): 이미지. 비었거나 `-`로 시작하면 거절한다(플래그로 읽히지 않게).
  - `command`(선택, 문자열 배열): 이미지 뒤에 그대로 붙는 argv. 셸을 거치지 않는다. 비면 이미지 기본 명령.
  - `detach`(선택, 기본 false): 띄워 두기.
  - `user`(선택): `--user`.
  - `read_only`(선택, 기본 false): `--read-only`.
  - `mounts`(선택): `[{host, container, ro}]`, bind 마운트. `host`·`container` 필수, `ro` 기본 false.
  - `env`(선택): `{"이름": "값"}`. 비밀이 아닌 값만 넣는다(이슈 본문).
  - `network`(선택, 기본 `none`): `none`·`bridge`만 받는다.
  - `pull`(선택, 기본 `missing`): `--pull`에 그대로 넘긴다(`missing`·`never`·`always`, 그 밖은 docker가 거절).
  - `name_prefix`(선택, 기본 `omcp-run`): 컨테이너 이름 앞부분. 이름은 `<name_prefix>-<임의 8자리 16진수>`.
  - `timeout`(선택, 기본 60초): 기다리는 방식에서 실행 제한. 띄워 두기에서는 쓰지 않는다.
- FR-3 늘 `--rm`과 `--name`을 붙이고, `network`·`pull`은 기본값도 명시해서 넘긴다. privileged·cap-add·device·pid·ipc·network host·포트 공개는 인자로 받지 않는다.
- FR-4 기다리는 방식(기본): `docker run --rm …`이 끝날 때까지 기다리고 이름, 종료 코드, stdout, stderr를 따로 돌려준다.
  - 컨테이너 명령의 0이 아닌 종료 코드는 오류가 아니라 결과다(시험에서 "파일 없음"도 답이므로).
  - 종료 코드 125(docker 자신이 실패: 이미지 없음, 마운트 실패, 이름 충돌 등)는 `IsError`로 stderr와 함께 돌려준다.
- FR-5 띄워 두기(`detach: true`): `docker run -d --rm …`로 띄우고 이름과 컨테이너 ID, 다음에 쓸 도구(`container_exec`, `container_stop`)를 알려준다. 명령이 곧 끝나면 컨테이너도 곧 지워지므로 오래 도는 명령(예: `["sleep","3600"]`)을 주라고 도구 설명에 적는다.
- FR-6 `timeout`: 기다리는 방식에서 `docker run`이 `timeout`초 안에 안 끝나거나 클라이언트가 취소하면, 그 이름의 컨테이너를 `docker kill`하고(`--rm`으로 지워짐) `IsError`로 알린다. 그때까지 받은 출력도 붙인다.
- FR-7 출력 길이: stdout·stderr 각각 앞 16384바이트까지 싣고(UTF-8 글자 중간이면 그 앞에서 끊음), 넘으면 `... [truncated: showed <보인 바이트> of <전체 바이트> bytes]`를 붙인다(LLD §5).
- FR-8 마운트 안전 조건(이슈 본문의 요청):
  - 허용 목록은 서버 프로세스의 환경 변수 `ORBSTACK_MCP_MOUNT_ROOTS`(절대 경로를 `:`로 구분)에서 읽는다. 비었거나 없으면 마운트가 있는 요청은 모두 거절한다(마운트 없는 실행은 된다).
  - `host`는 절대 경로여야 한다.
  - `host`(정리한 경로)나 실제 경로에 `.secrets`, `run/secrets`, `docker.sock`이 들어 있으면 대소문자와 상관없이 거절한다(macOS 기본 APFS는 대소문자를 가리지 않아 `.SECRETS`도 같은 폴더다).
  - `host`를 `filepath.EvalSymlinks`로 실제 경로로 바꾸고(없는 경로면 거절), 그 실제 경로가 허용 루트(이것도 실제 경로로 바꿈) 자신이거나 그 아래일 때만 받는다. `..`와 심볼릭 링크로 밖을 가리키는 경로는 여기서 걸린다. docker에는 검사한 실제 경로를 넘긴다.
  - `host`·`container`, 또는 `host`의 실제 경로에 `,`나 줄바꿈(`\r`, `\n`)이 있으면 거절한다(`--mount` 값은 CSV로 읽혀 쉼표로 키를 나누므로 쉼표가 있으면 `source`를 덮어쓸 수 있고, 줄바꿈이 있으면 첫 줄만 쓰여 `readonly`가 빠질 수 있다).
  - 거절은 docker를 부르기 전에 하고, 오류 문장에 허용 루트 목록은 싣지 않는다.
- FR-9 `env`: `-e 이름=값`으로 넘긴다. 이름이 비었거나 `=`를 담으면 이름만 적은 오류로 거절한다(docker의 오류 문장이 값을 되풀이하지 않게). 도구 자신이 만드는 결과·오류 문장에는 env 값을 싣지 않는다.

## 비기능 요구
- 비밀
  - env 값: 도구가 만드는 문장(머리말, 오류)에는 싣지 않는다. 오류의 docker 부분은 지금 `docker.CLI`처럼 `docker run`과 docker의 stderr만 담고 인자 목록은 담지 않는다. 띄워 두기 뒤 `container_inspect`는 #3대로 env 값을 가린다.
  - **사용자 결정 필요(QUESTIONS Q1)**: 컨테이너 명령의 stdout·stderr는 그대로(길이만 잘라) 돌려준다. 명령이 `env`를 찍거나 마운트한 파일을 읽으면 그 내용이 LLM으로 간다. 값은 원래 클라이언트가 넘긴 것이거나 허용 루트 안의 파일이다.
  - 허용 루트 아래에 비밀 폴더나 소켓이 있으면 루트째 마운트할 때 보인다. 도구는 폴더 안을 뒤지지 않는다. 루트에는 시험용 폴더만 두라고 README에 적는다.
- 시험: `docker.Mock` 단위 테스트(성공·오류·거절·시간 초과), `docker.CLI` 새 메서드는 `sh`로 짧게. 실제 Docker 확인은 `alpine:3.20`, `--pull never`(`pull: never`), 이름 `omcp-verify-37-…`(`name_prefix`), 임시 폴더로만.
- 명령은 exec 인자 배열로만 실행한다(셸 없음).

## 참고 (사용자 시험에 관한 사실, 설계 대상 아님)
- 파일 하나를 bind 마운트하면, 호스트 편집기가 새 파일을 쓰고 이름을 바꾸는 방식(원자적 교체)으로 고칠 때 컨테이너는 옛 파일을 계속 본다. 폴더를 마운트하면 교체도 보인다. 이것은 docker 동작이고 도구가 바꾸지 않는다.

## 범위 밖
- `docker rm`·`kill` 도구, 이미지·볼륨·네트워크 관리, 포트 공개, 이미지 빌드, MCP 어노테이션.
- 띄워 두기의 자동 종료, 남은 컨테이너 찾기·정리, 재시도, 허용 루트 안쪽 내용 검사.
- 시간 초과가 `docker run`의 create와 start 사이에 걸려 `Created` 상태 컨테이너가 남는 드문 경우(`--rm`은 시작된 컨테이너에만 적용됨). 처리하지 않고 알려진 한계로 둔다.
- 검사와 docker 실행 사이에 호스트 경로를 바꿔치기하는 경우.

## 받아들이는 조건
- AC-1 기다리는 방식: Mock에서 LLD §3의 정확한 인자로 `docker run --rm …`을 부르고, 결과에 이름·종료 코드·stdout·stderr가 나온다. 0이 아닌 코드는 오류가 아니고 125는 오류다.
- AC-2 띄워 두기: `run -d --rm …`을 부르고 이름·ID를 돌려준다. `timeout`은 인자에 영향을 주지 않는다.
- AC-3 시간 초과: `docker kill <그 이름>`을 부르고 `IsError`를 낸다. 다른 이름은 건드리지 않는다.
- AC-4 출력 자르기 표시가 정확하다.
- AC-5 거절: 허용 목록 없음, 상대 경로, 루트 밖, `..`/심볼릭 링크로 밖, 없는 경로, `.secrets`·`run/secrets`·`docker.sock`(대소문자만 다른 것 포함), 쉼표·줄바꿈, `network`이 `none`/`bridge` 밖, `image` 빈값·`-` 시작, env 이름 잘못. 모두 docker를 부르지 않는다(`len(mock.Calls()) == 0`).
- AC-6 env 값이 결과·오류 문장에 나오지 않는다.
- AC-7 `tools/list` 18개, `container_run`의 필수는 `image`뿐. README·CLAUDE.md가 코드와 맞는다. 전체 확인 명령 통과.
- AC-8 실제 확인(검증팀): 임시 폴더를 루트로 두고 마운트 → 읽기 → 호스트에서 고치기·지우기 → 다시 읽기가 맞고, 띄워 두기 → `container_exec` → `container_stop` 뒤 `omcp-verify-37-…` 컨테이너가 남지 않는다.
