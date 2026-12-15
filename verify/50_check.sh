#!/bin/sh
# #50 compose files·env: ExecCombinedEnv와 compose 도구 테스트를 실행한다(Docker를 부르지 않는다).
set -eu
cd "$(dirname "$0")/.."
go test ./docker ./tools -run 'TestCLIExec|TestMockExecCombinedEnv|TestComposeEnv|TestComposeFileArgs|TestHandleComposeUp|TestHandleComposeDown|TestHandleComposeService|TestToolsList_Required' -v
