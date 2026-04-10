#!/bin/sh
# uninstall.sh — remove the falai skill from ~/.claude/skills/
#
# Intentionally leaves ~/.config/falai/ alone so the API key survives
# a reinstall. Remove that manually if you want a full cleanup.

set -eu

TARGET="${HOME}/.claude/skills/falai"

if [ ! -e "$TARGET" ]; then
    printf 'Nothing to remove at %s\n' "$TARGET"
    exit 0
fi

rm -rf "$TARGET"
printf 'Uninstalled claude-skill-falai from %s\n' "$TARGET"
printf 'Config at ~/.config/falai/ left intact.\n'
