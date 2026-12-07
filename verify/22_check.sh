#!/bin/sh
# #22 IsError 래퍼 제거: 서버 경유 오류·성공 경로 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
out=$(go test ./tools -v -run 'TestCallTool_HandlerErrorIsError|TestCallTool_MissingRequiredKeyIsError|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault|TestCallTool_OptionalArgsOmitted')
echo "$out"
# go test -run은 맞는 테스트가 없어도 ok로 끝나므로 새 테스트가 실제로 PASS했는지 본다.
echo "$out" | grep -q -- "--- PASS: TestCallTool_HandlerErrorIsError " || { echo "missing PASS: TestCallTool_HandlerErrorIsError" >&2; exit 1; }
