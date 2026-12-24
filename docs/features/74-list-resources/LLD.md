# LLD — #74 이미지·네트워크·볼륨 목록 도구

## 1. 확인한 사실
이 Mac에서 읽기 명령으로만 확인했다(Docker 29.8.2, API 1.56, containerd 이미지 저장소, 컨테이너 19개 모두 실행 중).

| # | 사실 | 설계에 준 영향 |
|---|---|---|
| 1 | `docker images`는 태그 없는 이미지를 숨긴다(30줄). `-a`를 주면 나온다(31줄, 늘어난 하나가 `dangling=true` 이미지). `Repository`·`Tag`는 둘 다 `<none>`이다 | `images -a` |
| 2 | 태그가 여럿이면 같은 `ID`로 태그마다 한 줄이 나온다. 크기·만든 때·`Containers`는 줄마다 같다. `Tag`만 다른 경우와 `Repository`까지 다른 경우가 다 있었다 | ID로 묶기 |
| 3 | `images`의 `Containers`는 문자열 수다. `docker inspect`의 `.Image`로 센 수와 모든 줄에서 같았다 | 이미지는 명령 하나 |
| 4 | `ps`의 `Mounts`는 기본으로 긴 이름을 `…`로 자른다. 그대로 이으면 쓰는 볼륨 5개 중 2개가 안 쓰는 것으로 보였다. `--no-trunc`를 주면 `inspect`의 볼륨 마운트와 모두 같았다 | `ps`에 `--no-trunc` |
| 5 | `Mounts`는 쉼표로 이은 목록이고 볼륨은 이름, 바인드 마운트는 `/`로 시작하는 호스트 경로다 | 이름이 정확히 같은 것만 잇기, 경로는 출력하지 않음 |
| 6 | `ps`의 `Networks`는 쉼표로 이은 네트워크 이름이다(둘인 컨테이너도 있음). `network inspect`의 `Containers`와 모든 네트워크에서 같았다 | 네트워크 잇기 |
| 7 | `volume ls`의 `Links`·`Size`는 `N/A`다 | 볼륨도 `ps`로 잇기 |

확인하지 못한 것: 멈춘 컨테이너가 하나도 없어 실제로 보지 못했다.
- 이미지 수에 멈춘 컨테이너가 든다는 것은 Engine API 문서에 있다([ImageSummary](https://docs.docker.com/reference/api/engine/version/v1.57/schemas/ImageSummary/)의 `Containers`: "Includes both stopped and running containers"). API 1.51보다 옛 Docker는 이 수를 채우지 않는다. 그때는 docker가 준 값을 그대로 보인다.
- `ps -a`의 `Networks`·`Mounts`가 멈춘 컨테이너에도 채워지는지는 검증 때 확인한다(QUESTIONS Q1).

## 2. args와 자료형 (`tools/list_resources.go`)
```go
type listImagesArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only images with a repository:tag containing this text (case-sensitive; <none> matches untagged images)"`
}
type listNetworksArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only networks whose name contains this text (case-sensitive)"`
}
type listVolumesArgs struct {
	Name string `json:"name,omitempty" jsonschema:"show only volumes whose name contains this text (case-sensitive)"`
}

type imageInfo struct {
	ID         string `json:"ID"`
	Repository string `json:"Repository"`
	Tag        string `json:"Tag"`
	Size       string `json:"Size"`
	CreatedAt  string `json:"CreatedAt"`
	Containers string `json:"Containers"`
}

// namedResource is the part of docker network ls / volume ls JSON we use.
type namedResource struct {
	Name string `json:"Name"`
}
```
`containerInfo`(`tools/list_containers.go`)에는 `Mounts string` + `` `json:"Mounts"` ``를 더한다.

## 3. 함수
```go
func handleListImages(ctx context.Context, exec docker.Executor, args listImagesArgs) (string, error)
func handleListNetworks(ctx context.Context, exec docker.Executor, args listNetworksArgs) (string, error)
func handleListVolumes(ctx context.Context, exec docker.Executor, args listVolumesArgs) (string, error)

// parseJSONLines decodes docker's one-object-per-line JSON output, skipping blank lines.
func parseJSONLines[T any](output string) ([]T, error)

// listWithContainers lists "<kind> ls" names containing name, each with the containers
// (stopped ones too) whose uses() value, a comma-separated list, has that name.
func listWithContainers(ctx context.Context, exec docker.Executor, kind, name string, uses func(containerInfo) string) (string, error)

func registerListResources(server *mcp.Server, exec docker.Executor)
```
- `handleListNetworks`는 `listWithContainers(ctx, exec, "network", args.Name, func(c containerInfo) string { return c.Networks })`, `handleListVolumes`는 `"volume"`과 `c.Mounts`로 부른다.
- 비교는 `strings.Split(값, ",")`의 원소와 이름이 정확히 같은지로 한다.
- 순서는 docker가 준 순서 그대로다. 이미지는 ID가 처음 나온 순서, 태그도 나온 순서다.
- `registerListResources`는 세 도구를 `mcp.AddTool`로 등록한다. 방식은 `registerListContainers`와 같다.

## 4. 실행할 docker 인자 (모두 `Exec`)
| 도구 | 인자 배열 | Mock 키 |
|---|---|---|
| `list_images` | `images`, `-a`, `--format`, `{{json .}}` | `images -a --format {{json .}}` |
| `list_networks` | ① `network`, `ls`, `--format`, `{{json .}}` | `network ls --format {{json .}}` |
| `list_volumes` | ① `volume`, `ls`, `--format`, `{{json .}}` | `volume ls --format {{json .}}` |
| 위 둘 공통 | ② `ps`, `-a`, `--no-trunc`, `--format`, `{{json .}}` | `ps -a --no-trunc --format {{json .}}` |

①에서 보일 것이 없으면 ②를 부르지 않고 끝낸다.

## 5. 출력 형식 (이름은 모두 예시)
이미지: `<ID>  <크기>  <만든 때>  containers: <수>  <태그, 태그…>` (칸 사이는 빈칸 둘)
```
aaaaaaaaaaaa  222MB  2026-01-02 08:18:42 +0900 KST  containers: 1  shop-web:latest, shop-web:1.2
bbbbbbbbbbbb  4GB  2026-01-01 11:38:16 +0900 KST  containers: 0  <none>:<none>
```
네트워크·볼륨: `<이름>: <컨테이너, 컨테이너…>`. `State`가 `running`이 아니면 이름 뒤에 ` (<State>)`를 붙인다. 없으면 `(no containers)`.
```
shop_default: shop-web-1, shop-db-1 (exited)
old-test_default: (no containers)
```
보일 것이 없을 때(`<kind>s`는 `images`/`networks`/`volumes`):
- `name` 없음: `No <kind>s found.`
- `name` 있음: `No <kind>s found matching "<name>".` (`%q`)

## 6. 오류
- `fmt.Errorf("failed to list images: %w", err)`, 네트워크·볼륨은 `failed to list networks`·`failed to list volumes`. ②가 실패하면 `failed to list containers: %w`.
- JSON을 읽지 못하면 `failed to parse docker JSON: %w`(`parseJSONLines` 안에서 감싼다).

## 7. 도구 설명 (Description)
- `list_images`: `List Docker images (read-only), one line per image ID: ID, size, created time, number of containers using it (stopped ones included) and all its repository:tag names. Untagged images show as <none>:<none>.`
- `list_networks`: `List Docker networks (read-only) with the containers using each one. Stopped containers are included with their state, e.g. "db (exited)".`
- `list_volumes`: `List Docker volumes (read-only) with the containers using each one. Stopped containers are included with their state, e.g. "db (exited)".`

## 8. 문서
- `README.md`
  - Features: `**18 tools**` → `**21 tools**`
  - Core 표, `list_containers` 줄 다음에 세 줄:
    - ``| `list_images` | List images, one line per ID with all tags, size, created time and number of containers using it. Includes untagged images (`<none>:<none>`). |``
    - ``| `list_networks` | List networks with the containers using each one (stopped ones marked with their state). |``
    - ``| `list_volumes` | List volumes with the containers using each one (stopped ones marked with their state). |``
  - Arguments 표, `list_containers` 줄 다음에 세 줄: ``| `list_images` | — | `name` (all; case-sensitive partial match on `repository:tag`) |``, ``| `list_networks` | — | `name` (all; case-sensitive partial match) |``, ``| `list_volumes` | — | `name` (all; case-sensitive partial match) |``
- `CLAUDE.md`
  - `It exposes 18 tools` → `21 tools`, `18 tool handlers` → `21 tool handlers`
  - Key Design Decisions 끝에 한 줄: ``- **Image/network/volume lists are read-only**: `list_images` groups `docker images -a` rows by ID and uses docker's `Containers` count; `list_networks`/`list_volumes` match names against `Networks`/`Mounts` of `docker ps -a --no-trunc` (without `--no-trunc` long volume names are cut and look unused); commands, labels and host mount paths are not output``
- `docs/HANDOFF.md`의 도구 수는 운영 버전 이야기라 고치지 않는다(릴리스 때 배포팀).
