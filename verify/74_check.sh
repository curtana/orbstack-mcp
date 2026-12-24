#!/bin/sh
# #74 list_images·list_networks·list_volumes 테스트를 실행한다(Docker를 부르지 않는다).
set -eu
cd "$(dirname "$0")/.."
go test ./tools -run 'TestHandleListImages|TestHandleListNetworks|TestHandleListVolumes|TestHandleListContainers|TestToolsList_Required|TestProtocolVersions_ListTools|TestCallTool_HandlerErrorIsError' -v
