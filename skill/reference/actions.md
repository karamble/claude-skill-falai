# Action reference

Every action is a JSON object with an `action` field. Pass it to `invoke.sh` on stdin or as the first argument.

## ping

Validate the API key and check fal.ai connectivity.

**Request:**
```json
{"action": "ping"}
```

**Response (success):**
```json
{"ok": true, "action": "ping", "result": {"status": "ok", "message": "fal.ai API is reachable and API key is valid"}}
```

**Response (invalid key):**
```json
{"ok": false, "action": "ping", "error": "invalid API key", "code": "AUTH_ERROR"}
```

---

## list-models

Return all registered models grouped by type.

**Request:**
```json
{"action": "list-models"}
```

**Response:**
```json
{"ok": true, "action": "list-models", "result": {"text2image": [{"name": "flux/schnell", "description": "...", "type": "text2image"}, ...], "image2video": [...], ...}}
```

---

## generate-image

Generate images from text prompts or transform existing images.

**Required fields:**
- `model` — model name (e.g., `flux/schnell`, `ghiblify`)
- `prompt` — text prompt (for text-to-image models)
- `image_url` — source image URL (for image-to-image models like ghiblify, cartoonify)
- `image_urls` — array of image URLs (for edit models like flux-2-pro/edit)

**Optional fields:**
- `options` — model-specific options (image_size, num_images, seed, etc.)
- `download` — `true` to download result files locally
- `output_dir` — directory for downloads (default: current directory)

**Request (text-to-image):**
```json
{
  "action": "generate-image",
  "model": "flux/schnell",
  "prompt": "a hyperrealistic cat wearing sunglasses",
  "options": {"image_size": "landscape_4_3", "num_images": 1}
}
```

**Request (image-to-image):**
```json
{
  "action": "generate-image",
  "model": "ghiblify",
  "image_url": "https://example.com/photo.jpg"
}
```

**Request (image editing):**
```json
{
  "action": "generate-image",
  "model": "flux-2-pro/edit",
  "prompt": "change the background to a beach",
  "image_urls": ["https://example.com/photo.jpg"]
}
```

**Response:**
```json
{
  "ok": true,
  "action": "generate-image",
  "model": "flux/schnell",
  "result": {
    "images": [{"url": "https://fal.media/files/...", "content_type": "image/png", "width": 1024, "height": 768}],
    "seed": 42
  }
}
```

**Common options by model:**

| Option | Models | Values |
|--------|--------|--------|
| `image_size` | flux/schnell, flux-pro, flux-2, hidream | `square_hd`, `square`, `landscape_4_3`, `landscape_16_9`, `portrait_4_3`, `portrait_16_9` |
| `num_images` | most text2image | integer, default 1 |
| `seed` | most models | integer for reproducibility |
| `safety_tolerance` | flux-pro, flux-2-pro | `"1"` to `"6"` (higher = more permissive) |
| `output_format` | flux-2, hidream | `"jpeg"`, `"png"` |
| `negative_prompt` | hidream | text describing what to avoid |
| `guidance_scale` | hidream, flux-2 | float, controls prompt adherence |
| `aspect_ratio` | flux-pro/v1.1-ultra, nano-banana-2, nano-banana-2/edit | `"auto"`, `"21:9"`, `"16:9"`, `"3:2"`, `"4:3"`, `"5:4"`, `"1:1"`, `"4:5"`, `"3:4"`, `"2:3"`, `"9:16"` (nano-banana-2 also `"4:1"`/`"1:4"`/`"8:1"`/`"1:8"`; flux ultra also `"9:21"`) |
| `resolution` | nano-banana-2, nano-banana-2/edit | `"0.5K"`, `"1K"`, `"2K"`, `"4K"` (output size, default `"1K"`) |

> **nano-banana-2 note:** Nano Banana 2 (Google) uses `aspect_ratio` + `resolution`, NOT `image_size`. `output_format` also accepts `"webp"`. The `/edit` variant takes `image_urls` (up to 14 reference images) to compose/edit. Output is SynthID-watermarked. Pricing ~$0.08/image at 1K (scales with resolution).

---

## generate-video

Generate videos from text prompts or images.

**Required fields:**
- `model` — model name (e.g., `veo2`, `kling-video-v3-image`)
- `prompt` — text prompt for video content/motion
- `image_url` — source image URL (for image-to-video models)

**Optional fields:**
- `options` — model-specific options (duration, aspect_ratio, etc.)
- `download` — `true` to download the video locally
- `output_dir` — directory for downloads

**Request (image-to-video):**
```json
{
  "action": "generate-video",
  "model": "veo2",
  "prompt": "the camera slowly zooms in",
  "image_url": "https://example.com/photo.jpg",
  "options": {"duration": "5", "aspect_ratio": "16:9"}
}
```

**Request (text-to-video):**
```json
{
  "action": "generate-video",
  "model": "minimax/video-01-director",
  "prompt": "A golden retriever running on the beach, cinematic, 4K"
}
```

**Response:**
```json
{
  "ok": true,
  "action": "generate-video",
  "model": "veo2",
  "result": {"video": {"url": "https://fal.media/files/..."}}
}
```

Note: video responses vary by model. The URL may be in `result.video.url`, `result.url`, or `result.video_url`.

> **Seedance 2.0 dialogue & voice consistency.** Seedance generates synced audio with `generate_audio: true` (default). For spoken dialogue, put the line in **double quotes** in the prompt — the model lip-syncs it (phoneme-level, English). Keep dialogue clips **≤10s** (15s degrades audio sync). For a CONSISTENT voice across multiple clips, use `seedance-2.0-reference` (reference-to-video) and pass a voice sample as `audio_urls` (and the character/scene as `image_urls`) — both go inside `options`, e.g. `"options": {"image_urls": ["start.jpg"], "audio_urls": ["voice.mp3"], "duration": "9", "aspect_ratio": "16:9"}` — plus a prompt line like "use the reference audio for the speaker voice only (timbre/accent/delivery); she speaks only the new line; do not reuse its words." Reusing one approved clip's extracted audio (`ffmpeg -i clip1.mp4 -vn voice.mp3`) as the voice reference locks the whole set. `seedance-2.0-reference` accepts up to 9 `image_urls`, 3 `video_urls`, 3 `audio_urls` (passed via `options`, which the CLI merges into the request). Text-only voice descriptions DRIFT across clips; the audio reference is the actual lock. (Validated 2026-06-26.)

---

## generate-speech

Convert text to speech or change voice characteristics.

**Required fields:**
- `model` — model name (e.g., `elevenlabs-tts-turbo-v2.5`, `minimax-tts`)
- `text` — text to speak (for TTS models)
- `audio_url` — source audio URL (for voice changer)

**Optional fields:**
- `options` — model-specific options (voice settings, speed, etc.)
- `download` — `true` to download the audio locally
- `output_dir` — directory for downloads

**Request:**
```json
{
  "action": "generate-speech",
  "model": "elevenlabs-tts-turbo-v2.5",
  "text": "Hello, this is a test of text to speech generation."
}
```

---

## generate-music

Generate music from text descriptions.

**Required fields:**
- `model` — model name (e.g., `minimax-music-v2`, `stable-audio-25`)
- `prompt` — text description of the music

**Optional fields:**
- `options` — model-specific options
- `download` / `output_dir`

**Request:**
```json
{
  "action": "generate-music",
  "model": "minimax-music-v2",
  "prompt": "upbeat electronic dance music with a driving bass line"
}
```

---

## transcribe

Transcribe audio to text.

**Required fields:**
- `model` — model name (e.g., `elevenlabs-scribe-v2`)
- `audio_url` — URL of the audio file to transcribe

**Optional fields:**
- `options` — model-specific options (language_code, diarize, etc.)

**Request:**
```json
{
  "action": "transcribe",
  "model": "elevenlabs-scribe-v2",
  "audio_url": "https://example.com/audio.mp3"
}
```

---

## check-job

Check the status of a previously submitted async job.

**Required fields:**
- `response_url` — the response URL from the original submission

**Request:**
```json
{
  "action": "check-job",
  "response_url": "https://queue.fal.run/fal-ai/flux-schnell/requests/abc123"
}
```

**Response:**
```json
{"ok": true, "action": "check-job", "result": {"status": "IN_PROGRESS", "position": 0, "eta": 10}}
```

Status values: `IN_QUEUE`, `IN_PROGRESS`, `COMPLETED`, `FAILED`.

---

## get-job-result

Fetch the result of a completed job.

**Required fields:**
- `response_url` — the response URL from the original submission

**Request:**
```json
{
  "action": "get-job-result",
  "response_url": "https://queue.fal.run/fal-ai/flux-schnell/requests/abc123"
}
```
