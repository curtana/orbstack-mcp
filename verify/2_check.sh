#!/bin/sh
# #2 compose_up working_dir · 컨테이너 없음 오류 · 스키마 required 테스트를 실행한다.
set -eu
cd "$(dirname "$0")/.."
go test ./tools -run 'TestHandleComposeUp|TestHandleComposeDown|TestToolsList_Required' -v
