#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
engine=$(./desktop/engine-dir.sh)
# Mirror Kaiju's non-editor content layout from the read-only module cache.
mkdir -p bin/kaiju/game_content
find "$engine/editor/editor_embedded_content/editor_content" -type f \
    ! -path '*/editor_content/editor/*' ! -path '*/renderer/src/*' \
    -exec sh -c 'install -m 644 "$@" bin/kaiju/game_content/' sh {} +
test -s bin/kaiju/game_content/basic.material
for variant in aa clouds aa-clouds; do
    ./desktop/build-aa.sh "$variant"
done
