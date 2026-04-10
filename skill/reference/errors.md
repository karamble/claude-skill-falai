# Error reference

All errors return JSON with `"ok": false`, an `error` message, and a `code` string.

## Error codes

### CONFIG_ERROR
**Cause:** No API key configured.
**Fix:** Run the first-run setup flow to write `~/.config/falai/config.yaml`, or set the `FALAI_API_KEY` environment variable.

### AUTH_ERROR
**Cause:** The API key is invalid or expired.
**Fix:** Verify the key at https://fal.ai/dashboard/keys. Update `~/.config/falai/config.yaml` with a valid key.

### INVALID_INPUT
**Cause:** The JSON input is malformed or missing required fields.
**Fix:** Check the action reference (`actions.md`) for required fields. Ensure valid JSON syntax.

### INVALID_MODEL
**Cause:** The requested model name was not found in the registry, or the model type doesn't match the action.
**Fix:** Run `list-models` to see available models. Check spelling. Ensure you're using the right action for the model type (e.g., `generate-image` for image models, `generate-video` for video models).

### UNKNOWN_ACTION
**Cause:** The `action` field does not match any registered action.
**Fix:** Valid actions: `ping`, `list-models`, `generate-image`, `generate-video`, `generate-speech`, `generate-music`, `transcribe`, `check-job`, `get-job-result`.

### API_ERROR
**Cause:** The fal.ai API returned an error. This could be:
- Rate limiting (too many requests)
- Model temporarily unavailable
- Invalid request parameters
- Job failed during generation
- Network timeout

**Fix:** Read the error message for specifics. For rate limits, wait and retry. For invalid parameters, check `actions.md`. For persistent failures, check fal.ai status.

### HANDLER_ERROR
**Cause:** An unexpected error in the handler logic.
**Fix:** Report the full error message. This may indicate a bug in the CLI.

### MISSING_BINARY
**Cause:** The `falai-cli` binary was not found at the expected location.
**Fix:** Run `install.sh` from the repo root to build and install the binary.

## HTTP status codes from fal.ai

| Status | Meaning |
|--------|---------|
| 200 | Success |
| 401 | Unauthorized (bad API key) |
| 404 | Job not found (expired) |
| 422 | Validation error (bad parameters) |
| 429 | Rate limited |
| 500 | Internal server error |
