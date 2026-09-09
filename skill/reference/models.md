# Model catalog

All available models grouped by type. Use `{"action":"list-models"}` to get the live list from the CLI.

## Text to Image

| Model | Description |
|-------|-------------|
| `flux/schnell` | Fast Flux model, good quality, best default |
| `flux/dev` | Flux development model |
| `flux-pro/v1.1` | Professional quality Flux |
| `flux-pro/v1.1-ultra` | Highest quality, supports aspect ratios |
| `flux-2` | Next-gen Flux, fast and affordable |
| `flux-2-pro` | Next-gen Flux professional |
| `nano-banana-2` | Google Nano Banana 2, strong prompt adherence + text rendering (uses `aspect_ratio` + `resolution`) |
| `fast-sdxl` | Very fast SDXL generation |
| `stable-diffusion-v35-large` | Stable Diffusion 3.5 Large |
| `hidream-i1-full` | HiDream 17B, detailed, supports negative prompts |
| `hidream-i1-dev` | HiDream development version |
| `hidream-i1-fast` | HiDream fast version |

## Image to Image

| Model | Description | Requires |
|-------|-------------|----------|
| `ghiblify` | Studio Ghibli anime style | `image_url` |
| `cartoonify` | Pixar-style cartoon | `image_url` |
| `star-vector` | SVG vectorization | `image_url` |
| `flux-2-pro/edit` | AI-powered image editing | `image_urls`, `prompt` |
| `flux-2/edit` | Affordable image editing | `image_urls`, `prompt` |
| `nano-banana-2/edit` | Google Nano Banana 2 edit, up to 14 reference images | `image_urls`, `prompt` |

## Image to Video

| Model | Description |
|-------|-------------|
| `veo2` | Google Veo2 |
| `veo3` | Google Veo3, latest generation |
| `veo31fast` | Google Veo3.1 fast variant |
| `kling-video-image` | Kling Video from image |
| `kling-video-v25-image` | Kling V2.5 from image |
| `kling-video-v3-image` | Kling V3 from image |
| `kling-video-v3-pro-image` | Kling V3 Pro from image |
| `minimax/video-01-subject-reference` | Minimax with subject identity preservation |
| `minimax/video-01-live` | Minimax live generation |
| `luma-dream-machine` | Luma Labs Dream Machine |
| `ltx-video-13b` | LTX Video 13B |
| `grok-imagine-video` | xAI Grok Imagine Video |
| `seedance-2.0-image` | ByteDance Seedance from image |

## Text to Video

| Model | Description |
|-------|-------------|
| `kling-video-text` | Kling Video from text |
| `kling-video-v25-text` | Kling V2.5 from text |
| `kling-video-v3-text` | Kling V3 from text |
| `kling-video-v3-pro-text` | Kling V3 Pro from text |
| `kling-video-o3-text` | Kling O3 from text |
| `kling-video-o3-pro-text` | Kling O3 Pro from text |
| `minimax/video-01-director` | Camera movement control |
| `minimax/video-01` | High resolution, high frame rate |
| `minimax/hailuo-02` | Latest Minimax model |
| `hunyuan-video` | Tencent Hunyuan |
| `grok-imagine-video-text` | xAI Grok from text |
| `seedance-2.0-text` | ByteDance Seedance from text |

## Text to Speech

| Model | Description |
|-------|-------------|
| `elevenlabs/tts/turbo-v2.5` | ElevenLabs high quality TTS |
| `minimax-tts/text-to-speech` | Minimax TTS |
| `chatterbox-tts` | Chatterbox open model |
| `elevenlabs-dialog` | ElevenLabs multi-speaker dialog |

## Text to Music

| Model | Description |
|-------|-------------|
| `minimax-music-v2` | Minimax music generation |
| `stable-audio-25` | Stability AI music |

## Audio to Audio

| Model | Description | Requires |
|-------|-------------|----------|
| `elevenlabs-voice-changer` | Voice characteristic changing | `audio_url` |

## Audio to Text

| Model | Description | Requires |
|-------|-------------|----------|
| `elevenlabs/speech-to-text/scribe-v2` | Transcription with speaker diarization | `audio_url` |

## Video to Video

| Model | Description | Requires |
|-------|-------------|----------|
| `topaz-upscale-video` | Video upscaling | `video_url` |
| `sync-lipsync-v2` | Lip sync | `video_url`, `audio_url` |
| `kling-video-v26-motion-control` | Motion control editing | `video_url` |
| `kling-video-o3-edit` | Kling O3 video editing | `video_url` |
| `kling-video-o3-pro-edit` | Kling O3 Pro video editing | `video_url` |

## Video to Audio

| Model | Description | Requires |
|-------|-------------|----------|
| `mmaudio-v2` | Generate audio from video | `video_url` |

## Multi to Video

| Model | Description |
|-------|-------------|
| `seedance-2.0-reference` | ByteDance Seedance with reference |
