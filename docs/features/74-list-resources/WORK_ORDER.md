# WORK ORDER — #74 list_images, list_networks, list_volumes

Read SRS.md, HLD.md, LLD.md first. TDD: write each test, see it fail, then write code. Only read commands are allowed (`images`, `network ls`, `volume ls`, `ps`). Do not touch `docker/`, `main.go`, `go.mod` or other tools' behavior. Do not refactor existing parsers to use the new helper. Use fake names only in tests and docs.

Tests go in new `tools/list_resources_test.go` and call the handlers with `docker.NewMock()`.

Shared `ps` fixture, registered as `mock.On("ps -a --no-trunc --format {{json .}}", psLines, nil)`:
```
{"Names":"shop-web-1","State":"running","Networks":"shop_default,proxy","Mounts":"/home/user/private-dir,shop_data","Command":"\"run --token cmd-marker\"","Labels":"k=label-marker"}
{"Names":"shop-db-1","State":"exited","Networks":"shop_default","Mounts":"shop_data"}
```

## Task 1 — list_images
- Files: new `tools/list_resources.go`, new `tools/list_resources_test.go`
- Fixture, registered as `mock.On("images -a --format {{json .}}", imageLines, nil)`:
```
{"ID":"aaaaaaaaaaaa","Repository":"shop-web","Tag":"latest","Size":"222MB","CreatedAt":"2026-01-02 08:18:42 +0900 KST","Containers":"1"}
{"ID":"bbbbbbbbbbbb","Repository":"<none>","Tag":"<none>","Size":"4GB","CreatedAt":"2026-01-01 11:38:16 +0900 KST","Containers":"0"}
{"ID":"aaaaaaaaaaaa","Repository":"registry.test/shop-web","Tag":"1.2","Size":"222MB","CreatedAt":"2026-01-02 08:18:42 +0900 KST","Containers":"1"}
```
- Tests first:
  - `TestHandleListImages`: table on `Name`. Compare the whole result. Let A = `aaaaaaaaaaaa  222MB  2026-01-02 08:18:42 +0900 KST  containers: 1  shop-web:latest, registry.test/shop-web:1.2\n` and B = `bbbbbbbbbbbb  4GB  2026-01-01 11:38:16 +0900 KST  containers: 0  <none>:<none>\n`.
    - `""` → A+B
    - `"web:1."` → A (one matching tag shows all tags)
    - `"<none>"` → B
    - `"SHOP"` → `No images found matching "SHOP".` (case-sensitive)
  - `TestHandleListImages_Empty`: output `""` → `No images found.`
  - `TestHandleListImages_BadJSON`: output `not json` → error contains `failed to parse docker JSON`.
- Change: LLD §2, §3 (`parseJSONLines`, `handleListImages`), §5, §6.
- Done when: the tests above pass.

## Task 2 — list_networks and list_volumes
- Files: same as Task 1, plus `tools/list_containers.go` (add only the `Mounts` field to `containerInfo`)
- Tests first:
  - `TestHandleListNetworks`: `mock.On("network ls --format {{json .}}", …)` with `{"Name":"bridge"}`, `{"Name":"shop_default"}`, `{"Name":"proxy"}` (one per line) and the shared `ps` fixture. Whole result: `bridge: (no containers)\nshop_default: shop-web-1, shop-db-1 (exited)\nproxy: shop-web-1\n`. With `Name: "shop"`: only the `shop_default` line.
  - `TestHandleListVolumes`: `mock.On("volume ls --format {{json .}}", …)` with `{"Name":"shop_data"}`, `{"Name":"shop_data_old"}` and the shared `ps` fixture. Whole result: `shop_data: shop-web-1, shop-db-1 (exited)\nshop_data_old: (no containers)\n`. The exact comparison also shows that the host path, command and labels are not output.
  - `TestHandleListNetworks_NoMatch` / `TestHandleListVolumes_NoMatch`: only the `ls` key registered, `Name: "zzz"` → `No networks found matching "zzz".` / `No volumes found matching "zzz".`; `len(mock.Calls()) == 1` (no `ps`).
  - `TestHandleListVolumes_PsError`: `ls` registered with one volume, `ps` registered with an error → error contains `failed to list containers`.
- Change: LLD §3 (`listWithContainers` and the two handlers), §4 to §6.
- Done when: the tests above and all existing `TestHandleListContainers_*` pass.

## Task 3 — Registration
- Files: `tools/list_resources.go` (`registerListResources`, descriptions in LLD §7), `tools/register.go`, `tools/schema_test.go`
- Tests first (`tools/schema_test.go`):
  - `TestToolsList_Required`: add `"list_images": nil`, `"list_networks": nil`, `"list_volumes": nil`.
  - `TestProtocolVersions_ListTools`: 18 → 21 in both the condition and the message.
  - `TestCallTool_HandlerErrorIsError`: add, with empty args:
    - `list_images` → `failed to list images: unexpected docker command: docker images -a --format {{json .}}`
    - `list_networks` → `failed to list networks: unexpected docker command: docker network ls --format {{json .}}`
    - `list_volumes` → `failed to list volumes: unexpected docker command: docker volume ls --format {{json .}}`
- Change: add `registerListResources(server, exec)` right after `registerListContainers` in `RegisterAll`.
- Done when: `go test ./tools` passes.

## Task 4 — Docs
- Files: `README.md`, `CLAUDE.md`. Exact text in LLD §8.
- Done when: `grep -nE '18 tool' README.md CLAUDE.md` finds nothing, and the tool lists and arguments match the code. Leave `docs/HANDOFF.md` alone.

## Task 5 — Verify script and VERIFY.md
- Files: new `verify/74_check.sh` (executable), new `docs/features/74-list-resources/VERIFY.md`
- `verify/74_check.sh` runs `go test ./tools -run 'TestHandleListImages|TestHandleListNetworks|TestHandleListVolumes|TestHandleListContainers|TestToolsList_Required|TestProtocolVersions_ListTools|TestCallTool_HandlerErrorIsError' -v`; exits 0 on pass, non-zero on fail. It does not call Docker.
- `VERIFY.md` lists SRS AC-1 to AC-7 and the short real check below:
  - Build to a temp folder and call the three tools. Compare with `docker images -a`, `docker network ls`, `docker volume ls`. Do not copy real names into the report.
  - Stopped container (see QUESTIONS Q1 for the approved method): it must appear with its state under its network and its volume, and be counted for its image.
- Done when: `verify/74_check.sh` exits 0 and the full check passes: `test -z "$(gofmt -l .)" && go vet ./... && go test ./...`
