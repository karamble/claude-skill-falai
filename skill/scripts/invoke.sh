#!/bin/sh
# invoke.sh — run a JSON action against the falai-cli binary
#
# Usage:
#   echo '{"action":"ping"}' | invoke.sh
#   invoke.sh '{"action":"ping"}'
#
# Exit codes match falai-cli: 0=success, 1=bad input, 2=config error, 3=API error

set -eu

SKILL_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BINARY="${SKILL_DIR}/bin/falai-cli"

if [ ! -x "$BINARY" ]; then
    printf '{"ok":false,"error":"binary not found at %s — run install.sh to build it","code":"MISSING_BINARY"}\n' "$BINARY"
    exit 1
fi

if [ "$#" -ge 1 ]; then
    printf '%s' "$1" | "$BINARY"
else
    "$BINARY"
fi
