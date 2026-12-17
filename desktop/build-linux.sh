#!/bin/sh
# The tarball contains a relocatable prefix for Linux desktop environments.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d "$root/bin/linux.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
out="$tmp/GoFly"
mkdir -p "$out/bin"
cp -R desktop/kaiju/icons/linux/share "$out/"
./desktop/package-assets.sh "$out/share/gofly"
(cd desktop/kaiju && GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$out/bin/gofly" .)
tar -C "$tmp" -czf "$tmp/GoFly-linux-amd64.tar.gz" GoFly
mv "$tmp/GoFly-linux-amd64.tar.gz" "$root/bin/"
