#!/bin/sh
# #15 CLI 바이너리 이름 · orbstack_status · container_start/stop · compose_service · 스키마 required 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
go test ./docker -run 'TestNewCLINames|TestCLIExec_MissingBinaryNamedInError' -v
go test ./tools -run 'TestHandleOrbstackStatus|TestHandleContainerStart|TestHandleContainerStop|TestHandleComposeService|TestToolsList_Required|TestCallTool_OptionalArgsOmitted|TestCallTool_OrbstackStatus|TestCallTool_ContainerInspectMasksByDefault' -v
