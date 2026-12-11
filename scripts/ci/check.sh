#!/usr/bin/env bash
set -euo pipefail

export GOWORK=off
module=github.com/PapilioVPN/xray-node-bridge
root=$(pwd)
minimum=$(go list -m -f '{{.GoVersion}}')
test -z "$(find . -maxdepth 1 -type f -name '*.go' -print)"
test -z "$(gofmt -l bridge integration internal)"
go mod tidy -diff
go vet ./...
go test -race -count=1 ./...

consumer=$(mktemp -d)
trap 'find "$consumer" -depth -delete' EXIT
cd "$consumer"
awk '/^\x60\x60\x60go$/{in_example=1; next} /^\x60\x60\x60$/{if(in_example) exit} in_example' "$root/README.md" > main.go
test -s main.go
go mod init example.org/bridge-quickstart
go mod edit -go="$minimum" -replace "$module=$root"
go get "$module/bridge@v0.0.0"
go build .
