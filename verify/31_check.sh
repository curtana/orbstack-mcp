#!/bin/sh
# #31 SDK v1.9.0: go.mod 판과 SDK 경유 테스트(핸들러 오류, 키 없음, 프로토콜 버전, 스키마)를 확인한다.
set -eu
cd "$(dirname "$0")/.."
grep -q '^require github.com/modelcontextprotocol/go-sdk v1.9.0$' go.mod
out=$(go test ./tools -v -run 'TestCallTool_HandlerErrorIsError|TestCallTool_MissingRequiredKeyIsError|TestProtocolVersions_ListTools|TestToolsList_Required')
echo "$out"
# go test -run은 맞는 테스트가 없어도 ok로 끝나므로 PASS 줄을 본다.
for name in TestCallTool_HandlerErrorIsError TestCallTool_MissingRequiredKeyIsError TestProtocolVersions_ListTools TestToolsList_Required; do
  echo "$out" | grep -q -- "--- PASS: $name " || { echo "missing PASS: $name" >&2; exit 1; }
done
