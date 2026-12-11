#!/usr/bin/env bash
set -euo pipefail

out=$1
mkdir -p "$out"
cd "$out"
asset=xray-node-1.0.0-linux-amd64-native.tar.gz
sha256=9510edff7daaf6c8e0e320be59a7afb956a67116ba051feaf97fa1561f6c2a99
if [[ ! -f $asset ]]; then
  curl -fsSL --retry 2 --max-time 120 \
    "https://github.com/PapilioVPN/xray-node/releases/download/v1.0.0/$asset" \
    -o "$asset"
fi
printf '%s  %s\n' "$sha256" "$asset" | sha256sum --check
tar -xzf "$asset"
(cd xray-node && sha256sum --check MANIFEST.sha256)
