#!/bin/sh
# Runs Blood 0.0.25 in its container, which sees only this folder: sh blood.sh test
here=$(cd "$(dirname "$0")" && (pwd -W 2>/dev/null || pwd))
MSYS_NO_PATHCONV=1 exec docker run --rm -v "$here:/work" -v discordblood-cache:/root/.cache/blood blood-toolchain:0.0.25 blood "$@"
