# Architecture

## Overview

```
Claude Code
    │
    ▼
invoke.sh (shell script)
    │
    ▼  stdin: JSON action
falai-cli (Go binary)
    │
    ├─ config.Load() → ~/.config/falai/config.yaml
    ├─ cli.Dispatch() → route action to handler
    │      │
    │      ├─ findModel() → fal package model registry
    │      ├─ executeGeneration() → fal.ai HTTP queue API
    │      │      ├─ POST submit job
    │      │      ├─ Poll status (5s interval)
    │      │      └─ GET final result
    │      └─ DownloadFile() (optional)
    │
    ▼  stdout: JSON response
Claude Code
```

## Key design decisions

### Model-agnostic handlers

The CLI does NOT use the fal package's typed request structs (`FluxSchnellRequest`, `Veo2Request`, etc.) or its `GenerateImage`/`GenerateVideo` methods. Instead, it:

1. Uses the fal model registry (`GetModels`) to look up model endpoints and types
2. Builds a raw `map[string]interface{}` request body from the JSON input
3. Submits directly to fal.ai's HTTP queue API
4. Polls for completion using the standard queue protocol
5. Returns the raw JSON response

This means **any model registered in the fal package is automatically available** without per-model handler code. When braibot's fal package is updated with new models, rebuilding the CLI binary is sufficient.

### Queue protocol

fal.ai uses an async queue:

1. `POST https://queue.fal.run/fal-ai{endpoint}` with request body → returns `{response_url, queue_id, status, position, eta}`
2. `GET {response_url}/status?logs=1` every 5 seconds → returns `{status, position, eta, logs}`
3. When status is `COMPLETED`: `GET {response_url}` → returns the final result
4. Status values: `IN_QUEUE`, `IN_PROGRESS`, `COMPLETED`, `FAILED`

### Separation of concerns

- **fal package** (from braibot): model registry only (names, descriptions, endpoints, types)
- **internal/cli**: HTTP client, queue polling, progress reporting, file download, action dispatch
- **internal/config**: config file management
- **skill/**: Claude Code skill definition, shell scripts, documentation

### Config security

- API key in `~/.config/falai/config.yaml` (file mode 0600, directory mode 0700)
- `FALAI_API_KEY` environment variable as override
- Key is NEVER logged, printed in output, or included in error messages
- `.gitignore` excludes config files
