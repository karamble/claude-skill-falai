# claude-skill-falai

A [Claude Code](https://docs.anthropic.com/en/docs/claude-code) skill for generating images, videos, audio, and music using the [fal.ai](https://fal.ai) API.

## What it does

This skill gives Claude Code the ability to generate AI content by wrapping the [fal.ai Go client](https://github.com/karamble/braibot/tree/master/pkg/fal) into a CLI binary that Claude can invoke. Supports 50+ models across multiple categories:

- **Images**: Flux, SDXL, HiDream, Stable Diffusion (text-to-image and image editing)
- **Style transfer**: Ghibli, Pixar cartoon, SVG vectorization
- **Video**: Veo, Kling, Minimax, Hunyuan, Luma, Seedance (from text or images)
- **Speech**: ElevenLabs, Minimax TTS, Chatterbox
- **Music**: Minimax Music, Stable Audio
- **Transcription**: ElevenLabs Scribe
- **Voice changing**: ElevenLabs Voice Changer

## Requirements

- [Claude Code](https://docs.anthropic.com/en/docs/claude-code) CLI or IDE extension
- Go 1.24+ (for building the CLI binary)
- A fal.ai API key ([get one here](https://fal.ai/dashboard/keys))

## Install

```sh
git clone https://github.com/karamble/claude-skill-falai.git
cd claude-skill-falai
./install.sh
```

This builds the `falai-cli` binary and installs the skill into `~/.claude/skills/falai/`.

## First use

Open Claude Code and ask it to generate something:

> "Generate an image of a cat wearing sunglasses"

Claude will:
1. Detect the skill needs configuration
2. Ask for your fal.ai API key
3. Write the key securely to `~/.config/falai/config.yaml`
4. Verify the key works
5. Generate the image

## Usage examples

Once configured, just ask Claude naturally:

- "Generate a high-quality image of a mountain landscape"
- "Convert this photo to Ghibli style" (with an image URL)
- "Create a 5-second video of a dog running on a beach"
- "Read this text aloud" (text-to-speech)
- "Generate background music for a nature documentary"
- "Transcribe this audio file"

Claude will choose an appropriate model and present options when multiple models fit.

## Configuration

The API key is stored at `~/.config/falai/config.yaml` (mode 0600, directory mode 0700). This file is never committed to git.

```yaml
api_key: "your-fal-ai-api-key"
timeout: 300    # optional, seconds
debug: false    # optional
```

Environment variable `FALAI_API_KEY` overrides the file.

## Updating

When the fal package in braibot is updated with new models:

```sh
cd /path/to/claude-skill-falai
go get -u github.com/karamble/braibot@latest
go build -o skill/bin/falai-cli ./cmd/falai-cli/
./install.sh --force
```

New models are automatically available without CLI code changes.

## Uninstall

```sh
./uninstall.sh
```

This removes `~/.claude/skills/falai/` but leaves `~/.config/falai/` intact.

## Security

- API keys are stored in `~/.config/falai/config.yaml` with file mode 0600
- The config directory has mode 0700
- API keys are never logged, printed, or included in CLI output
- The `.gitignore` excludes config files, the compiled binary, and go.work

## Architecture

The skill consists of:

- **`cmd/falai-cli/`** — Go CLI entry point (reads config, stdin JSON, dispatches actions)
- **`internal/cli/`** — Action handlers, HTTP client for fal.ai queue API, progress reporting, file download
- **`internal/config/`** — Config file reading with env var override
- **`skill/`** — Skill definition (SKILL.md), shell scripts, reference docs (installed to ~/.claude/skills/falai/)

The CLI uses its own lightweight HTTP client to communicate with fal.ai's async queue API, and imports the [braibot fal package](https://github.com/karamble/braibot/tree/master/pkg/fal) only for its model registry (names, descriptions, endpoints, types). This means any model registered in the fal package is automatically available without per-model handler code.

## License

ISC License. See [LICENSE](LICENSE).

## Related

- [braibot](https://github.com/karamble/braibot) — the bot framework containing the fal.ai Go client
- [claude-skill-modx](https://github.com/karamble/claude-skill-modx) — Claude Code skill for MODX CMS management
