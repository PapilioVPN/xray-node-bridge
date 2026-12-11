#!/usr/bin/env bash
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
schema=internal/grpcapi/nodev1
mapping="Mnode.proto=github.com/PapilioVPN/xray-node-bridge/$schema"
protoc -I "$schema" --go_out="paths=source_relative:$schema" --go_opt="$mapping" \
  --go-grpc_out="paths=source_relative:$schema" --go-grpc_opt="$mapping" "$schema/node.proto"
