#!/bin/sh
# Common assets for the portable desktop builds. Run from the project root.
set -eu
dest=${1:?destination directory required}
test -f bin/kaiju/game_content/basic.material || { echo "Prepare Kaiju game_content first." >&2; exit 1; }
mkdir -p "$dest"
cp -R bin/kaiju/game_content desktop/third_party/kaiju/licenses "$dest/"
# GoFly's own licence at the top; the engine's MIT licence with the others.
cp desktop/third_party/kaiju/LICENSE "$dest/licenses/third-party/Kaiju-LICENSE.txt"
cp desktop/third_party/kaiju/AUTHORS.md "$dest/licenses/third-party/Kaiju-AUTHORS.md"
cp LICENSE docs/validation/credits.txt README.md "$dest/"
cp docs/validation/NotoEmoji-OFL.txt "$dest/licenses/third-party/"
for f in bin/gofly-*.spv; do
    if [ -f "$f" ]; then cp "$f" "$dest/"; fi
done
