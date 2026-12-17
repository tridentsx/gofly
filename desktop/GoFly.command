#!/bin/sh
set -eu
cd "$(dirname "$0")"
if command -v brew >/dev/null 2>&1 && [ -z "${VULKAN_SDK:-}" ]; then
    VULKAN_SDK=$(brew --prefix molten-vk 2>/dev/null || true)
    export VULKAN_SDK
fi
exec ./GoFly.app/Contents/MacOS/GoFly -hd -menu -field ridge-hd "$@"
