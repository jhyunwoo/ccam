#!/bin/sh
# The checks that must pass before a push, run on this machine (there is no
# hosted CI): go vet, also for Linux and Windows so their code still builds,
# the race tests, golangci-lint and the launch-path timings.
# Other Linux distributions are not tested; for Windows, run
# scripts/windows-test.sh from WSL.
set -eu
cd "$(dirname "$0")/.."

go vet ./...
GOOS=linux go vet ./...
GOOS=windows go vet ./...
go test -race ./...
golangci-lint run
scripts/perf-check.sh
echo "ci: ok"
