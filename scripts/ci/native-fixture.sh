#!/usr/bin/env bash
set -euo pipefail

out=$1
mkdir -p "$out"
cd "$out"
asset=xray-node-0.1.0-alpha.2-linux-amd64-native.tar.gz
sha256=e8a8a76580893707cd2d1380c57088f3b0725ad78becfdf06be459a2e64ff387
if [[ ! -f $asset ]]; then
  curl -fsSL --retry 2 --max-time 120 \
    "https://github.com/PapilioVPN/xray-node/releases/download/v0.1.0-alpha.2/$asset" \
    -o "$asset"
fi
printf '%s  %s\n' "$sha256" "$asset" | sha256sum --check
tar -xzf "$asset"
(cd xray-node && sha256sum --check MANIFEST.sha256)
