# Examples

Copy-paste JSON payloads for common tasks.

## System

### Verify API key
```json
{"action": "ping"}
```

### List all available models
```json
{"action": "list-models"}
```

## Image Generation

### Quick image with Flux Schnell
```json
{"action": "generate-image", "model": "flux/schnell", "prompt": "a serene mountain landscape at sunset"}
```

### High-quality image with Flux Pro Ultra
```json
{"action": "generate-image", "model": "flux-pro/v1.1-ultra", "prompt": "professional product photo of a leather watch on marble", "options": {"aspect_ratio": "1:1"}}
```

### Image with download
```json
{"action": "generate-image", "model": "flux/schnell", "prompt": "abstract geometric art", "download": true, "output_dir": "./generated"}
```

### Nano Banana 2 (Google) with aspect ratio + resolution
```json
{"action": "generate-image", "model": "nano-banana-2", "prompt": "a cinematic character reference sheet on a mid-gray seamless studio backdrop", "options": {"aspect_ratio": "16:9", "resolution": "2K"}, "download": true, "output_dir": "./generated"}
```

### Nano Banana 2 edit (compose with reference images)
```json
{"action": "generate-image", "model": "nano-banana-2/edit", "prompt": "place the character from the first image into the outfit from the second image on a mid-gray seamless backdrop", "image_urls": ["https://example.com/character.png", "https://example.com/outfit.png"], "options": {"aspect_ratio": "3:4"}}
```

### Multiple images
```json
{"action": "generate-image", "model": "flux/schnell", "prompt": "cute robot illustration", "options": {"num_images": 4}}
```

### HiDream with negative prompt
```json
{"action": "generate-image", "model": "hidream-i1-full", "prompt": "photorealistic portrait", "options": {"negative_prompt": "blurry, low quality, cartoon", "guidance_scale": 7.5}}
```

### Reproducible with seed
```json
{"action": "generate-image", "model": "flux/schnell", "prompt": "pixel art castle", "options": {"seed": 42}}
```

## Image Transformation

### Ghibli style
```json
{"action": "generate-image", "model": "ghiblify", "image_url": "https://example.com/photo.jpg"}
```

### Cartoon style
```json
{"action": "generate-image", "model": "cartoonify", "image_url": "https://example.com/photo.jpg"}
```

### SVG vectorization
```json
{"action": "generate-image", "model": "star-vector", "image_url": "https://example.com/logo.png"}
```

### Edit an image
```json
{"action": "generate-image", "model": "flux-2-pro/edit", "prompt": "replace the sky with a starry night", "image_urls": ["https://example.com/landscape.jpg"]}
```

## Video Generation

### Video from image (Veo2)
```json
{"action": "generate-video", "model": "veo2", "prompt": "slow zoom in with gentle wind", "image_url": "https://example.com/scene.jpg", "options": {"duration": "5", "aspect_ratio": "16:9"}}
```

### Video from text (Minimax Director)
```json
{"action": "generate-video", "model": "minimax/video-01-director", "prompt": "[Truck in] A golden retriever running on a beach at sunset"}
```

### Video from text (Kling)
```json
{"action": "generate-video", "model": "kling-video-v3-text", "prompt": "A timelapse of a flower blooming, macro photography"}
```

### Download video
```json
{"action": "generate-video", "model": "veo2", "prompt": "pan across a cityscape", "image_url": "https://example.com/city.jpg", "download": true, "output_dir": "./videos"}
```

## Speech & Audio

### Text-to-speech
```json
{"action": "generate-speech", "model": "elevenlabs/tts/turbo-v2.5", "text": "Welcome to our podcast. Today we discuss the future of AI."}
```

### Generate music
```json
{"action": "generate-music", "model": "minimax-music-v2", "prompt": "calm ambient electronic music for a nature documentary"}
```

### Transcribe audio
```json
{"action": "transcribe", "model": "elevenlabs/speech-to-text/scribe-v2", "audio_url": "https://example.com/interview.mp3"}
```

### Voice changing
```json
{"action": "generate-speech", "model": "elevenlabs-voice-changer", "audio_url": "https://example.com/voice.mp3"}
```

## Job Management

### Check job status
```json
{"action": "check-job", "response_url": "https://queue.fal.run/fal-ai/veo2/requests/abc123"}
```

### Get completed job result
```json
{"action": "get-job-result", "response_url": "https://queue.fal.run/fal-ai/veo2/requests/abc123"}
```
