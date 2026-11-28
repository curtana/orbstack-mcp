#!/bin/sh
# #3 container_inspect 환경 변수 값 가리기 · MCP 경유 기본값 · 스키마 required 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
go test ./tools -run 'TestMaskEnvEntry|TestHandleContainerInspect|TestCallTool_ContainerInspectMasksByDefault|TestToolsList_Required|TestCallTool_OptionalArgsOmitted' -v
