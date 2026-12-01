#!/bin/sh
# #8 SDK v1.8.0: go.mod 버전, 새 동작 테스트, 기존 SDK 경유 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
grep -q '^require github.com/modelcontextprotocol/go-sdk v1.8.0$' go.mod
out=$(go test ./tools -run 'TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault' -v)
echo "$out"
# go test -run은 맞는 테스트가 없어도 ok로 끝나므로 새 테스트가 실제로 PASS했는지 본다.
for name in TestCallTool_MissingRequiredKeyIsError TestProtocolVersions_ListTools \
  TestProtocolVersions_ListTools/2025-06-18 TestProtocolVersions_ListTools/2025-11-25 TestProtocolVersions_ListTools/2026-07-28; do
  echo "$out" | grep -q -- "--- PASS: $name " || { echo "missing PASS: $name" >&2; exit 1; }
done
