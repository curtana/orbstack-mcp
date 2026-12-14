#!/bin/sh
# #37 container_run: ExecResult와 container_run 테스트를 실행한다(Docker를 부르지 않는다).
set -eu
cd "$(dirname "$0")/.."
go test ./docker -run 'TestCLIExecResult|TestMockExecResult' -v
go test ./tools -run 'TestHandleContainerRun|TestTruncateOutput|TestRunSuffix|TestToolsList_Required|TestCallTool_ContainerRun' -v
