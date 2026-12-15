# HLD — #50 `files`·`env`

## 구성 요소
| 층 | 바뀌는 것 |
|---|---|
| `docker/executor.go` | `Executor`에 메서드 하나 `ExecCombinedEnv(ctx, env, args...)` |
| `docker/cli.go` | `ExecCombinedEnv`: `cmd.Env = append(os.Environ(), env...)`. `ExecCombined`는 이것을 `env=nil`로 부른다 |
| `docker/mock.go` | `ExecCombinedEnv`: 지금 `On` 키로 답하고, 받은 env를 기록해 `Envs()`로 돌려준다 |
| `tools/compose_up_down.go` | 두 args에 `Files`·`Env`, 공용 함수 `composeFileArgs`·`composeEnv`, 두 핸들러가 `ExecCombinedEnv`를 쓴다, 설명 문구 |
| `tools/compose_service.go` | args에 `Files`·`Env`, 핸들러가 위 공용 함수와 `ExecCombinedEnv`를 쓴다, 설명 문구 |
| `main.go`, `tools/register.go` | 바뀌지 않는다(도구 수 18 그대로) |

도구 경계: `tools/`는 인자를 읽어 docker 인자 배열과 환경 추가분(`NAME=value` 목록)을 만들고 결과 문자열을 만든다. `docker/`는 받은 배열과 환경으로 `docker` CLI를 실행한다. 셸을 거치지 않는다.

## 데이터 흐름
```
compose_up {project, services?, working_dir?, build?, files?, env?}
  → composeEnv(env): 이름 검사, 이름순 "NAME=value" 목록   (잘못되면 여기서 오류, docker 호출 없음)
  → workDir: working_dir 또는 discoverWorkDir(ps → inspect)   (지금과 같음, env 없이)
  → composeFileArgs(workDir, files): ["-f", 절대경로, ...]
  → ExecCombinedEnv(env, "compose","--project-directory",workDir,"-p",project, -f…, "up","-d"[,"--build"], services…)
  → 지금과 같은 결과 텍스트

compose_down {project, remove_volumes?, files?, env?}          → … -f… "down"[,"--volumes"]
compose_service {project, service, action, working_dir?, build?, files?, env?} → … -f… <action 인자>
```

## 확인한 사실 (Docker Compose v5.5.0, 일회용 프로젝트 `omcp-verify-50-a`/`-b`, alpine:3.20, 끝나고 지움)
1. `-f` 상대 경로는 `--project-directory`가 아니라 **프로세스 현재 폴더** 기준이다. 다른 폴더에서 `--project-directory <dir> -f compose.acct.yaml`을 주면 `open <현재 폴더>/compose.acct.yaml: no such file or directory`.
2. docker compose 프로세스 환경의 변수가 compose 파일 `${VAR}`에 치환된다(라벨 값으로 확인).
3. `-f` 없이 `-p`만 주어도 `stop`·`restart --no-deps`·`down`은 프로젝트 라벨로 그 컨테이너를 다룬다. 작업 폴더에 다른 서비스만 있는 `compose.yaml`이 있어도 그렇다.
4. `-f` 없이 `up -d --no-deps <svc>`는 작업 폴더에 compose 파일이 없으면 `no configuration file provided: not found`로 실패한다. 파일은 주고 env를 빼면 변수가 빈 값(기본값)으로 치환되어 컨테이너를 다시 만든다.
5. 컨테이너에 `com.docker.compose.project.config_files` 라벨(절대 경로)이 붙는다.

## 고른 방식
- **환경 전달: `Executor`에 `ExecCombinedEnv(ctx, env []string, args ...string)`를 더한다.**
  - 기존 세 메서드와 호출부는 그대로다. 구현은 `CLI`와 `Mock` 둘뿐이다.
  - compose 도구는 모두 `ExecCombined`를 쓰므로 그 짝 하나면 된다.
  - `CLI.ExecCombined`는 `ExecCombinedEnv(ctx, nil, args...)`를 부른다. `cmd.Env = append(os.Environ(), nil...)`은 `cmd.Env`가 nil일 때와 같은 환경이라 동작이 그대로다.
  - 같은 이름이 두 번 있으면 Go `os/exec`가 뒤의 것을 쓴다. 그래서 `env`가 서버 환경을 덮는다.
  - Mock은 키(`On`)를 바꾸지 않고 env를 따로 기록해, 기존 테스트가 그대로 통과하고 새 테스트는 `Envs()`로 env를 단언한다.
- **세 핸들러는 늘 `ExecCombinedEnv`를 부른다.** `env`가 없으면 nil을 넘긴다. 분기를 두지 않는다.
- **`files` 상대 경로는 서버가 작업 폴더와 합친다(`filepath.Join`).** 사실 1 때문에 합치지 않으면 서버 프로세스의 현재 폴더에서 찾는다. `cmd.Dir`를 정하는 방식보다 `Executor`에 인자를 하나 덜 더한다. 합친 절대 경로가 Mock 키에 보여 테스트로 확인하기 쉽다.
- **절대 경로는 그대로 둔다.** 막을 이유가 없고 docker compose가 그대로 받는다. `..`·작업 폴더 밖도 막지 않는다. 경로 검사는 원칙상 덧붙이지 않고, 읽을 수 없는 파일은 docker가 오류를 낸다. compose 파일은 서버가 읽지 않고 docker compose가 읽는다.
- **env 이름 검사(빈 이름, `=` 포함)만 둔다.** `A=B: x`는 `A=B=x`가 되어 다른 변수(`A`)가 조용히 설정된다. 요청한 기능이 틀리게 동작하는 경우라 막는다. `container_run`에 같은 검사와 같은 오류 문구가 이미 있다. 그 밖의 이름 규칙은 보지 않는다.
- **`env` 값은 결과에 넣지 않는다.** 머리말 형식을 바꾸지 않으므로 값이 들어갈 곳이 없다. `CLI` 오류 문구도 `docker compose: …`로 env를 담지 않는다. 값은 AI 클라이언트가 보낸 것이라 다시 보여 줄 필요가 없다.
- **`files`를 안 줄 때는 지금대로 둔다(`config_files` 라벨을 쓰지 않음).** 사실 3에 따라 down·stop·restart는 파일 없이 프로젝트 이름으로 동작한다. 파일이 필요한 것은 up인데, up은 호출하는 쪽이 같은 `files`·`env`를 줘야 한다(env는 라벨로도 알 수 없다). 도구 설명에 "같은 프로젝트에는 같은 files·env를 준다"고 적는다.

## 버린 방식
- **ctx에 env를 싣기(`docker.WithEnv(ctx, …)`)**: 인터페이스는 안 바뀌지만, 같은 ctx로 부르는 `discoverWorkDir`의 `ps`·`inspect`에도 env가 몰래 붙는다. 시그니처에서 보이지 않아 실수하기 쉽다.
- **`Exec`·`ExecResult`에도 Env 짝 더하기**: 쓰는 곳이 없다.
- **기존 메서드 시그니처에 env 인자 추가**: 모든 호출부와 테스트가 바뀐다.
- **`cmd.Dir = workDir`로 상대 경로 풀기**: `Executor`에 폴더 인자가 하나 더 필요하다.
- **`config_files` 라벨로 파일 찾기**: 발견 경로가 하나 늘고(inspect 형식·라벨 없음 처리), env는 어차피 찾을 수 없어 up 문제를 풀지 못한다. 사실 3으로 down·stop·restart는 필요 없다.
- **경로·env 이름 규칙 검사 확장, 위험 변수(`DOCKER_HOST` 등) 차단**: 원칙상 넣지 않는다.
