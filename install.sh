#!/bin/sh
# install.sh — build the falai-cli binary and copy the skill tree into ~/.claude/skills/falai/
#
# This script builds from source, so Go 1.24+ is required. It does not create
# ~/.config/falai/ or write any API keys. The first-run init flow (triggered
# when you ask Claude to generate something) handles configuration.

set -eu

SKILL_NAME="falai"
TARGET="${HOME}/.claude/skills/${SKILL_NAME}"
SOURCE="$(cd "$(dirname "$0")" && pwd)"
FORCE=0

for arg in "$@"; do
    case "$arg" in
        -f|--force)
            FORCE=1
            ;;
        -h|--help)
            cat <<EOF
Usage: $0 [--force]

Builds the falai-cli binary and copies the skill tree into
~/.claude/skills/${SKILL_NAME}/.

Options:
  -f, --force   Overwrite an existing installation.
  -h, --help    Show this help and exit.

Requires: Go 1.24+
EOF
            exit 0
            ;;
        *)
            printf 'install.sh: unknown argument: %s\n' "$arg" >&2
            exit 1
            ;;
    esac
done

# Check Go availability
if ! command -v go >/dev/null 2>&1; then
    printf 'install.sh: Go is required but not found.\n' >&2
    printf 'Install Go 1.24+ from https://go.dev/dl/\n' >&2
    exit 1
fi

# Check for existing installation
if [ -e "$TARGET" ] && [ "$FORCE" -eq 0 ]; then
    printf 'install.sh: target already exists: %s\n' "$TARGET" >&2
    printf 'Pass --force to overwrite, or remove it first with ./uninstall.sh\n' >&2
    exit 1
fi

if [ "$FORCE" -eq 1 ] && [ -e "$TARGET" ]; then
    printf 'Removing existing installation at %s\n' "$TARGET"
    rm -rf "$TARGET"
fi

# Build the binary
printf 'Building falai-cli binary...\n'
mkdir -p "${SOURCE}/skill/bin"
cd "$SOURCE"
go build -o "${SOURCE}/skill/bin/falai-cli" ./cmd/falai-cli/
printf 'Build successful.\n'

# Copy skill tree
mkdir -p "${HOME}/.claude/skills"
cp -R "${SOURCE}/skill" "$TARGET"

# Make scripts and binary executable
chmod +x "${TARGET}/scripts/"*.sh 2>/dev/null || true
chmod +x "${TARGET}/bin/falai-cli"

cat <<EOF

Installed claude-skill-falai into:
  ${TARGET}

Next steps:
  1. Open Claude Code in any directory.
  2. Ask Claude: "Generate an image of a sunset over mountains."
  3. Claude will ask for your fal.ai API key (get one at https://fal.ai/dashboard/keys),
     write it to ~/.config/falai/config.yaml, verify it works, and generate the image.

To uninstall later:
  ./uninstall.sh

Docs:
  ${TARGET}/SKILL.md
  ${TARGET}/reference/actions.md
  ${TARGET}/reference/models.md
EOF
