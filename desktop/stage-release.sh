#!/bin/sh
set -eu
# Only clear the generated packaging directory.
rm -rf bin/release-assets
./desktop/prepare-kaiju.sh
mkdir -p bin/release-assets/linux bin/release-assets/mac
cp -R desktop/kaiju/icons/linux/share bin/release-assets/linux/
cp -R desktop/kaiju/icons/macos/GoFly.app desktop/GoFly.command bin/release-assets/mac/
./desktop/package-assets.sh bin/release-assets/windows
./desktop/package-assets.sh bin/release-assets/linux/share/gofly
./desktop/package-assets.sh bin/release-assets/mac/GoFly.app/Contents/Resources
