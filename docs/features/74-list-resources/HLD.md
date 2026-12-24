# HLD — #74 이미지·네트워크·볼륨 목록 도구

## 구성 요소
| 파일 | 바뀌는 것 |
|---|---|
| `tools/list_resources.go` (새 파일) | 세 도구의 args·핸들러·등록 |
| `tools/list_containers.go` | `containerInfo`에 `Mounts` 필드 하나 |
| `tools/register.go` | `registerListResources(server, exec)` 한 줄 |
| `docker/`, `main.go` | 바뀌지 않는다 |

도구 경계: `tools/`가 docker 인자를 정하고 JSON 줄을 읽어 거르고 글로 만든다. `docker/`는 지금의 `Executor.Exec`로 실행만 한다.

## 데이터 흐름
```
list_images   {name?} → images -a      → ID로 묶기 → name으로 거르기 → 글
list_networks {name?} → network ls     → name으로 거르기 → ps -a --no-trunc → Networks로 잇기 → 글
list_volumes  {name?} → volume ls      → name으로 거르기 → ps -a --no-trunc → Mounts로 잇기   → 글
```

## 고른 방식 (이슈의 "설계에서 정할 것")
1. **도구 셋: `list_images`, `list_networks`, `list_volumes`. 인자는 모두 `name` 하나.**
   - `list_containers`와 이름이 나란해 고르기 쉽다. 종류마다 보일 항목이 다르고, 종류 인자와 그 값 검사가 필요 없다.
   - 코드는 비슷하므로 `compose_up_down.go`처럼 한 파일에 둔다.
2. **멈춘 컨테이너도 넣는다.** 멈춘 컨테이너도 이미지·네트워크·볼륨을 잡고 있어, 빼면 남은 것으로 잘못 보인다.
   - 이미지: `docker images`가 주는 `Containers` 값을 쓴다. 요청이 "있는지"라서 수면 충분하고 명령 하나로 끝난다.
   - 네트워크·볼륨: `docker ps -a --no-trunc`의 `Networks`·`Mounts`에서 이름이 같은 것을 찾는다. 명령 하나로 모든 컨테이너를 본다.
3. **이미지는 ID마다 한 줄, 태그는 쉼표로 잇는다.** 줄이 태그마다 나뉘면 한 이미지가 여러 개로 보인다. 태그 없는 이미지는 docker 표기 그대로 `<none>:<none>`이다. 남은 이미지를 찾는 것이 목적이므로 `-a`로 늘 넣는다.
4. **이름 거르기는 대소문자를 구분하는 부분 일치이고 Go에서 한다(`strings.Contains`).** 세 도구가 같은 규칙이 된다. `name: "<none>"`으로 태그 없는 이미지만 볼 수도 있다.

## 버린 방식
- **도구 하나(`list_resources {type}`)**: 도구 수는 덜 늘지만 종류 값 검사가 필요하고 설명이 길어진다.
- **docker 쪽 거르기**: `docker images <이름>`은 부분 일치가 아니라 참조 패턴이라 네트워크·볼륨과 규칙이 달라진다.
- **`docker network inspect`의 `Containers`**: 네트워크를 모두 inspect해야 하고, 볼륨에는 같은 것이 없어 `ps`가 따로 필요하다.
- **`docker ps -a --filter volume=…`·`network=…`·`ancestor=…`**: 항목마다 명령을 한 번씩 부른다. `ancestor`는 그 이미지에서 파생된 이미지의 컨테이너도 잡는다.
- **`docker inspect`로 이미지별 컨테이너 이름 찾기**: `ps`에는 이미지 ID가 없어 명령이 둘 더 든다. 요청은 "있는지"다.
