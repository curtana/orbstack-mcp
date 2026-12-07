# VERIFY — #31 MCP Go SDK v1.8.0 → v1.9.0

## 실행
```sh
verify/31_check.sh         # 어디서 불러도 된다. 통과하면 0
test -z "$(gofmt -l .)" && go vet ./... && go test ./...   # 전체 확인
```
`verify/31_check.sh`는 `go.mod`의 `require github.com/modelcontextprotocol/go-sdk v1.9.0` 줄을 확인하고, `TestCallTool_HandlerErrorIsError`·`TestCallTool_MissingRequiredKeyIsError`·`TestProtocolVersions_ListTools`·`TestToolsList_Required`를 `-v`로 돌려 넷 모두 `--- PASS: <이름> ` 줄이 있는지 본다. 없으면 `missing PASS: <이름>`을 찍고 1로 끝난다.

## 살펴볼 조건
- `go.mod`·`go.sum` 차이(`go get …@v1.9.0 && go mod tidy` 결과 그대로, LLD §1과 같음)
  - `go.mod`: `require github.com/modelcontextprotocol/go-sdk v1.8.0` → `v1.9.0` 한 줄. `go 1.25.0`과 indirect 8개는 그대로.
  - `go.sum`: `go-sdk v1.8.0` 두 줄 → `go-sdk v1.9.0` 두 줄(`h1:XVjB…`, `/go.mod h1:dL7u…`). 다른 줄은 그대로.
- 제품 코드(`main.go`, `tools/*.go`, `docker/`)와 기존 테스트는 바뀌지 않았다. 새 테스트 없음(QUESTIONS 2).
- `verify/8_check.sh`: `v1.8.0` grep 줄을 빼고 2행 주석만 LLD §5.2대로 바꿨다. 테스트 실행과 `--- PASS` 확인은 그대로.
- `verify/31_check.sh`·`8`·`1`·`2`·`3`·`15`·`22_check.sh` 모두 0(저장소 밖 폴더에서 불러 확인).

## stdio 짧은 실제 확인 (LLD §5.4)
기능 브랜치(`123a1bf`)를 임시 폴더에 빌드해 했다(`go version -m`에서 go-sdk `v1.9.0`). 끝난 뒤 폴더를 지웠다. Docker는 부르지 않았다. 운영 바이너리는 건드리지 않았다.

(a) `initialize`

| 보낸 버전 | `protocolVersion` | `tools/list` | id 3 `get_logs {"container":""}` | id 4 `get_logs {}` |
|---|---|---|---|---|
| `2025-06-18` | `2025-06-18` | 17 | `isError True`, `error None`, `container name or ID is required` | `isError True`, `error None`, `validating "arguments": validating root: required: missing properties: ["container"]` |
| `2025-11-25` | `2025-11-25` | 17 | 같음 | 같음 |

(b) `server/discover`(`2026-07-28`): `supportedVersions` `['2026-07-28', '2025-11-25', '2025-06-18', '2025-03-26', '2024-11-05']`, 이어서 `tools/list` 17.

둘 다 LLD §5.4의 기대와 같다.

## 한 번만 한 확인
- `go.mod`를 잠시 `v1.8.0`으로 바꾸면 `verify/31_check.sh`가 1로 끝나는 것을 보고 되돌렸다.
- 올리기 전(v1.8.0)에도 위 테스트 4개가 PASS였다(기준선).

## 운영 확인
Claude Code(`/mcp`)와 Claude 데스크톱(앱 재시작)에서 다시 연결해 도구 17개를 보는 확인은 v0.5.0 릴리스 뒤에 PM이 맡는다. 이 브랜치의 조건이 아니다.

## 설계와 다르게 한 곳
- 없음.
