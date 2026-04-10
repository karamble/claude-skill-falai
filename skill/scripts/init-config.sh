#!/bin/sh
# init-config.sh — interactive fal.ai API key setup
#
# This script is for non-Claude users who want to configure the skill
# manually. When using Claude Code, Claude will collect the API key
# via AskUserQuestion and write the config file directly.

set -eu

CONFIG_DIR="${HOME}/.config/falai"
CONFIG="${CONFIG_DIR}/config.yaml"

if [ -f "$CONFIG" ]; then
    printf 'Config already exists at %s\n' "$CONFIG"
    printf 'Edit it directly or remove it and re-run this script.\n'
    exit 0
fi

printf 'fal.ai API Key Setup\n'
printf '====================\n\n'
printf 'Get your API key at: https://fal.ai/dashboard/keys\n\n'
printf 'Enter your fal.ai API key: '
read -r api_key

if [ -z "$api_key" ]; then
    printf 'Error: API key cannot be empty.\n' >&2
    exit 1
fi

mkdir -p "$CONFIG_DIR"
chmod 700 "$CONFIG_DIR"

cat > "$CONFIG" << EOF
api_key: "${api_key}"
timeout: 300
EOF

chmod 600 "$CONFIG"

printf '\nConfig written to %s\n' "$CONFIG"
printf 'You can now use the fal.ai skill in Claude Code.\n'
