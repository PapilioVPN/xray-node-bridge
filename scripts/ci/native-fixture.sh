#!/usr/bin/env bash
set -euo pipefail

out=$1
mkdir -p "$out"
cd "$out"
asset=xray-node-0.1.0-alpha.3-linux-amd64-native.tar.gz
sha256=e92b4e4c000510d01218ca368a4306eff02fbba03a2aa9dc36fe408141904c0f
if [[ ! -f $asset ]]; then
  curl -fsSL --retry 2 --max-time 120 \
    "https://github.com/PapilioVPN/xray-node/releases/download/v0.1.0-alpha.3/$asset" \
    -o "$asset"
fi
printf '%s  %s\n' "$sha256" "$asset" | sha256sum --check
tar -xzf "$asset"
(cd xray-node && sha256sum --check MANIFEST.sha256)
