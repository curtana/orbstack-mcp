#!/bin/sh
# #1 도구 스키마 required 필드 · 필수 인자 빈 값 검사 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
go test ./tools -run 'TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestHandleRestartService_EmptyContainer|TestHandleContainerExec_Empty|TestHandleLogDiff_EmptyArgs|TestHandleComposeLogs_EmptyProject|TestHandleComposeUp_EmptyProject|TestHandleComposeDown_EmptyProject' -v
