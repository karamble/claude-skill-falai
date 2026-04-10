#!/bin/sh
# detect-config.sh — check if the fal.ai config exists
#
# On success: prints the config file path and exits 0
# On failure: prints a message to stderr and exits 1

set -eu

CONFIG="${HOME}/.config/falai/config.yaml"

if [ -f "$CONFIG" ]; then
    printf '%s\n' "$CONFIG"
    exit 0
fi

printf 'detect-config.sh: no config at %s\n' "$CONFIG" >&2
exit 1
