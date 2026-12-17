#!/bin/sh
# Build a portable Apple Silicon test folder with the prepared Kaiju assets.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
test -f bin/kaiju/game_content/basic.material || { echo "Prepare Kaiju game_content first." >&2; exit 1; }
tmp=$(mktemp -d "$root/bin/mac.XXXXXXXX")
trap 'rm -rf "$tmp"' EXIT
out="$tmp/GoFly"
mkdir "$out"
cp -R desktop/kaiju/icons/macos/GoFly.app "$out/"
contents="$out/GoFly.app/Contents"
mkdir -p "$contents/MacOS"
./desktop/package-assets.sh "$contents/Resources"
(cd desktop/kaiju && GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o "$contents/MacOS/GoFly" .)
cp desktop/GoFly.command "$out/"
chmod +x "$out/GoFly.command"
(cd "$tmp" && zip -qr GoFly-mac-arm64.zip GoFly)
mv "$tmp/GoFly-mac-arm64.zip" "$root/bin/"
