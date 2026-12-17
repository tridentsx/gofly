#!/bin/sh
# The module declares kaijuengine.com inside the upstream src directory.
set -eu
cd "$(dirname "$0")/kaiju"
export GOTOOLCHAIN=${KAIJU_GO:-go1.27.4}
go mod download kaijuengine.com
go list -m -f '{{.Dir}}' kaijuengine.com
