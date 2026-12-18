#!/bin/sh
# Keep the engine and its generated runtime assets outside the game modules.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
if [ -z "${GOFLY_RC_ASSETS:-}" ]; then
    for folder in "$HOME/Downloads/rc-assets" /mnt/c/Users/*/Downloads/rc-assets; do
        if [ -d "$folder" ]; then export GOFLY_RC_ASSETS="$folder"; break; fi
    done
fi
export GOFLY_RC_ASSETS=${GOFLY_RC_ASSETS:-$root}
if [ ! -f bin/kaiju/game_content/basic.material ]; then ./desktop/prepare-kaiju.sh; fi
mode=
clouds=
for arg in "$@"; do
    case "$arg" in
        -aa|-aa=true) mode=aa ;;
        -clouds|-clouds=true) clouds=clouds ;;
    esac
done
if [ -n "$clouds" ]; then mode=${mode:+aa-}clouds; fi
if [ -n "$mode" ]; then
    ./desktop/build-aa.sh "$mode"
elif [ desktop/kaiju/field_noise.glsl -nt bin/gofly-ground.spv ] || \
     [ desktop/kaiju/landscape.glsl -nt bin/gofly-ground.spv ] || [ desktop/kaiju/lake.glsl -nt bin/gofly-lake.spv ]; then
    ./desktop/build-aa.sh aa
fi
platform=linux
case "${1:-}" in
    -windows) platform=windows; shift ;;
    -linux) shift ;;
    -build) ;; # Preserve the original Linux build-only command.
    *) if [ -n "${WSL_DISTRO_NAME:-}" ] || grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
           platform=windows
       fi ;;
esac
if [ "$platform" = linux ]; then export GOFLY_RC_ASSETS=$(realpath "$GOFLY_RC_ASSETS"); fi
cd desktop/kaiju
if [ "$platform" = windows ]; then
    GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H=windowsgui" -o "$root/bin/gofly-kaiju.exe" .
    if [ "${1:-}" = "-build" ]; then exit 0; fi
    content=$(wslpath -w "$root/bin/kaiju/game_content")
    if [ -n "${GOFLY_RC_ASSETS:-}" ]; then
        assets=$(wslpath -w "$GOFLY_RC_ASSETS")
        set -- -assets "$assets" "$@"
    fi
    exec "$root/bin/gofly-kaiju.exe" -content "$content" "$@"
fi
GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} CGO_ENABLED=0 go build -o "$root/bin/gofly-kaiju" .
if [ "${1:-}" = "-build" ]; then exit 0; fi
exec "$root/bin/gofly-kaiju" "$@"
