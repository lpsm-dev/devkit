#!/bin/sh
set -eu

# The shared Go workflow supplies Go. Use its module proxy when the pinned
# linter is absent so its checks also run on hosted runners.
version=v2.16.0
if command -v golangci-lint >/dev/null 2>&1 &&
    golangci-lint version | grep -F "has version ${version#v} " >/dev/null; then
    exec golangci-lint run
fi
exec go run "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$version" run
