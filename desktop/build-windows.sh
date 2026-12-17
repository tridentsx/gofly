#!/bin/sh
# Go automatically links the architecture-specific icon resource in package main.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
./desktop/run-kaiju.sh -windows -build
tmp=$(mktemp -d "$root/bin/windows.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
./desktop/package-assets.sh "$tmp/GoFly"
cp bin/gofly-kaiju.exe "$tmp/GoFly/GoFly.exe"
(cd "$tmp" && zip -qr GoFly-windows-amd64.zip GoFly)
mv "$tmp/GoFly-windows-amd64.zip" "$root/bin/"
