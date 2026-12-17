#!/bin/sh
# Build the upstream non-editor sample from a local, pinned source checkout.
set -eu
pin=1d92bd99a61bb5810b5d34449f205ea2ccf2744f
cd "${1:?pass the path to a Kaiju checkout with submodules}"
if [ "$(git rev-parse HEAD)" != "$pin" ]; then
    echo "Expected Kaiju $pin" >&2
    exit 1
fi
go version
cd src
CGO_ENABLED=0 go build -o ../gofly-kaiju-smoke .
cd ..
exec ./gofly-kaiju-smoke
