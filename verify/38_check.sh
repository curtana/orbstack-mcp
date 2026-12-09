#!/bin/sh
# #38 build 옵션: compose_up·compose_down·compose_service 핸들러 테스트와 required 표를 실행한다.
set -eu
cd "$(dirname "$0")/.."
go test ./tools -run 'TestHandleComposeUp|TestHandleComposeDown|TestHandleComposeService|TestToolsList_Required' -v
