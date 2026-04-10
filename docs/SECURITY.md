# Security

## API key protection

The fal.ai API key grants access to paid generation services. It is treated as a secret:

- **Storage**: `~/.config/falai/config.yaml` with file mode `0600` inside a directory with mode `0700`
- **Never in git**: `.gitignore` excludes config files, and the skill ships only `config.yaml.example` with a placeholder
- **Never in output**: The CLI never logs, prints, or includes the API key in JSON responses or error messages
- **Environment variable**: `FALAI_API_KEY` is supported as an override for CI/CD use but should not be used in shell history on shared systems

## Network communication

- All API calls go to `https://queue.fal.run/fal-ai` over HTTPS
- The API key is sent in the `Authorization: Key <key>` header
- No other credentials are transmitted

## Media URLs

- fal.ai returns temporary media URLs for generated content
- These URLs expire and should not be relied upon for permanent storage
- Use `download: true` to save files locally

## Cost control

- Each generation request costs against the user's fal.ai balance
- The SKILL.md instructs Claude to confirm before expensive operations (batch generation, video models, pro models)
- There is no built-in spending limit in the CLI; use fal.ai's dashboard to set spending limits

## Threat model

| Threat | Mitigation |
|--------|-----------|
| API key leaked in git | `.gitignore`, config in `~/.config/` not in project |
| API key in process list | Key is read from file/env, not passed as CLI argument |
| Unauthorized generation | File permissions (0600/0700) restrict access to the user |
| Man-in-the-middle | HTTPS for all API communication |
| Unexpected cost | SKILL.md cost awareness section, fal.ai dashboard limits |
