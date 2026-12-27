#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git clone --quiet --depth=1 https://github.com/v2fly/domain-list-community.git "$tmp/dlc"
git -C "$tmp/dlc" rev-parse HEAD
cp tr-domains.txt "$tmp/dlc/data/tr"
cd "$tmp/dlc"
go run . --datapath=./data --outputdir="$tmp" --outputname=geosite.dat
go run "$root/scripts/verify.go" "$root/tr-domains.txt" "$tmp/geosite.dat"
cd "$root"
test "$(stat -c%s "$tmp/geosite.dat")" -gt 1000000
mv "$tmp/geosite.dat" geosite.dat
sha256sum geosite.dat >geosite.dat.sha256
