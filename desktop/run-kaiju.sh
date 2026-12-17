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
pin=1d92bd99a61bb5810b5d34449f205ea2ccf2744f
if [ "$(git -C bin/kaiju rev-parse HEAD)" != "$pin" ]; then
    echo "Expected bin/kaiju at $pin. See docs/desktop.md." >&2
    exit 1
fi
if [ ! -f bin/kaiju/game_content/basic.material ]; then
    echo "Missing game_content. Run ./desktop/prepare-kaiju.sh." >&2
    exit 1
fi
mode=
clouds=
for arg in "$@"; do
    case "$arg" in
        -aa|-aa=true) mode=aa ;;
        -clouds|-clouds=true) clouds=clouds ;;
    esac
done
if [ -n "$clouds" ]; then mode=${mode:+aa-}clouds; fi
if [ -n "$mode" ]; then ./desktop/build-aa.sh "$mode"; fi
platform=linux
case "${1:-}" in
    -windows) platform=windows; shift ;;
    -linux) shift ;;
    -build) ;; # Preserve the original Linux build-only command.
    *) if [ -n "${WSL_DISTRO_NAME:-}" ] || grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
           platform=windows
       fi ;;
esac
if [ "$platform" = linux ] && [ "${1:-}" = "-usb" ]; then
    device=${2:?pass an SDL device index}
    (cd desktop && CGO_ENABLED=1 go build -o "$root/bin/gofly-reader" .)
fi
cd desktop/kaiju
if [ "$platform" = windows ]; then
    GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o "$root/bin/gofly-kaiju.exe" .
    if [ "${1:-}" = "-build" ]; then exit 0; fi
    content=$(wslpath -w "$root/bin/kaiju/game_content")
    if [ -n "${GOFLY_RC_ASSETS:-}" ]; then
        assets=$(wslpath -w "$GOFLY_RC_ASSETS")
        set -- -assets "$assets" "$@"
    fi
    exec "$root/bin/gofly-kaiju.exe" -content "$content" "$@"
fi
GOTOOLCHAIN=${KAIJU_GO:-go1.27.4} CGO_ENABLED=0 go build -o "$root/bin/gofly-kaiju" .
case "${1:-}" in
    -build) exit 0 ;;
    -usb) shift 2; "$root/bin/gofly-reader" -usb "$device" -stream | "$root/bin/gofly-kaiju" -radio "$@" ;;
    *) exec "$root/bin/gofly-kaiju" "$@" ;;
esac
