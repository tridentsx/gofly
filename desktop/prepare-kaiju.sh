#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
pin=1d92bd99a61bb5810b5d34449f205ea2ccf2744f
if [ ! -e bin/kaiju ]; then
    tmp=$(mktemp -d bin/engine.XXXXXXXX)
    git init -q "$tmp"
    git -C "$tmp" fetch --depth=1 https://github.com/KaijuEngine/kaiju.git "$pin"
    git -C "$tmp" checkout -q --detach "$pin"
    mv "$tmp" bin/kaiju
fi
(
    cd bin/kaiju
    test "$(git rev-parse HEAD)" = "$pin" || { echo "Expected Kaiju $pin" >&2; exit 1; }
    # Mirror the non-editor sample's flat resource directory without opening a window.
    mkdir -p game_content
    git ls-files src/editor/editor_embedded_content/editor_content/ |
    while IFS= read -r file; do
        case "$file" in
            */editor_content/editor/*|*/renderer/src/*) continue ;;
        esac
        cp "$file" game_content/
    done
    test -s game_content/basic.material
)
for variant in aa clouds aa-clouds; do
    ./desktop/build-aa.sh "$variant"
done
