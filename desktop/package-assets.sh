#!/bin/sh
# Common assets for the portable desktop builds. Run from the project root.
set -eu
dest=${1:?destination directory required}
test -f bin/kaiju/game_content/basic.material || { echo "Prepare Kaiju game_content first." >&2; exit 1; }
mkdir -p "$dest"
cp -R bin/kaiju/game_content bin/kaiju/licenses bin/kaiju/LICENSE bin/kaiju/AUTHORS.md "$dest/"
cp docs/validation/credits.txt README.md "$dest/"
cp docs/validation/NotoEmoji-OFL.txt "$dest/licenses/third-party/"
for f in bin/gofly-*.spv; do
    if [ -f "$f" ]; then cp "$f" "$dest/"; fi
done
