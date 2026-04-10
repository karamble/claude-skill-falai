# Troubleshooting

## Binary not found

**Symptom:** `invoke.sh` returns `MISSING_BINARY` error.
**Cause:** The `falai-cli` binary hasn't been built or installed.
**Fix:** Run `./install.sh` from the repo root. Requires Go 1.24+.

## Invalid API key

**Symptom:** `ping` returns `AUTH_ERROR`.
**Fix:**
1. Verify your key at https://fal.ai/dashboard/keys
2. Update `~/.config/falai/config.yaml` with the correct key
3. Ensure no extra whitespace or quotes around the key

## Model not found

**Symptom:** `INVALID_MODEL` error when generating.
**Cause:** Model name is misspelled or doesn't exist in the current fal package version.
**Fix:**
1. Run `{"action":"list-models"}` to see available models
2. Check model names are exact (e.g., `flux/schnell` not `flux-schnell`)
3. If a model you expect is missing, update the fal package and rebuild

## Job timeout

**Symptom:** Generation hangs or times out.
**Cause:** The default timeout is 300 seconds. Video and music generation can take longer.
**Fix:** Increase the timeout in `~/.config/falai/config.yaml`:
```yaml
timeout: 600
```

## Queue position not advancing

**Symptom:** Progress shows the job stuck in queue.
**Cause:** fal.ai is under heavy load.
**Fix:** Wait. The job will eventually be processed. Check fal.ai status for outages.

## Download fails

**Symptom:** Generation succeeds but download fails.
**Cause:** The output directory doesn't exist or isn't writable, or the URL has expired.
**Fix:**
1. Ensure the output directory path is valid
2. Re-run the generation if the URL has expired (fal.ai URLs are temporary)

## Empty response

**Symptom:** Generation returns but the result has no images/video/audio.
**Cause:** The model may have filtered the content (safety checker) or the request parameters were invalid.
**Fix:**
1. Check if the model has a safety checker option that can be adjusted
2. Simplify the prompt and try again
3. Check the raw result for error details

## Config file permissions

**Symptom:** Config loads but seems empty or wrong.
**Fix:** Verify the config file:
```sh
ls -la ~/.config/falai/config.yaml  # Should be -rw------- (0600)
ls -ld ~/.config/falai/             # Should be drwx------ (0700)
```

## Updating to get new models

When the braibot fal package is updated with new models:
```sh
cd /path/to/claude-skill-falai
go get -u github.com/karamble/braibot@latest
go build -o skill/bin/falai-cli ./cmd/falai-cli/
./install.sh --force
```
