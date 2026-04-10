# Changelog

## [Unreleased]

### Added
- Initial release of claude-skill-falai
- Go CLI binary (`falai-cli`) wrapping the braibot fal.ai package
- Model-agnostic handler design — any model in the fal registry works automatically
- Actions: `ping`, `list-models`, `generate-image`, `generate-video`, `generate-speech`, `generate-music`, `transcribe`, `check-job`, `get-job-result`
- Async queue polling with progress reporting to stderr
- Optional file download for generated media
- Secure config at `~/.config/falai/config.yaml` (0600)
- FALAI_API_KEY environment variable override
- Shell scripts: `invoke.sh`, `detect-config.sh`, `init-config.sh`
- SKILL.md with first-run self-setup flow, model recommendation guide, and update procedure
- Full reference documentation: actions, models, examples, errors, troubleshooting
- install.sh / uninstall.sh scripts
