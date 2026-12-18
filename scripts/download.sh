#!/usr/bin/env bash
set -euo pipefail

repo=FDeghy/Iran-v2ray-rules
tag=$(gh release view --repo "$repo" --json tagName --jq .tagName)
[[ "$tag" =~ ^[0-9]{12}$ ]] || { echo "Unexpected release tag: $tag" >&2; exit 1; }
args=()
for file in Country.mmdb Country-lite.mmdb Services.mmdb Security-ip.mmdb CDN.mmdb \
    geoip.dat geosite.dat geosite-ir.dat geosite-lite.dat security.dat; do
    args+=(-p "$file" -p "$file.sha256sum")
done
gh release download "$tag" --repo "$repo" -D input "${args[@]}"
echo "Source: https://github.com/$repo/releases/tag/$tag"
