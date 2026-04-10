// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// handleGenerateSpeech handles text-to-speech generation.
func handleGenerateSpeech(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.Model == "" {
		return ErrorResponse("generate-speech", "INVALID_INPUT", "missing required field: model"), nil
	}

	model, ok := findModel(input.Model)
	if !ok {
		return ErrorResponse("generate-speech", "INVALID_MODEL", fmt.Sprintf("model not found: %s", input.Model)), nil
	}

	if !strings.Contains(model.Type, "speech") && model.Type != "audio2audio" {
		return ErrorResponse("generate-speech", "INVALID_MODEL", fmt.Sprintf("model %s is type %s, not a speech model", input.Model, model.Type)), nil
	}

	reqBody := buildSpeechRequestBody(input)

	if input.Options != nil {
		for k, v := range input.Options {
			if _, exists := reqBody[k]; !exists {
				reqBody[k] = v
			}
		}
	}

	progress := &ProgressWriter{}

	result, err := executeGeneration(ctx, env.APIKey, model.Endpoint, reqBody, env.Timeout, env.Debug, progress)
	if err != nil {
		return ErrorResponse("generate-speech", "API_ERROR", err.Error()), nil
	}

	if input.Download {
		result, err = downloadAudioResult(result, input, env)
		if err != nil {
			progress.Error(fmt.Sprintf("download failed: %v", err))
		}
	}

	return &Response{
		OK:     true,
		Action: "generate-speech",
		Model:  input.Model,
		Result: result,
	}, nil
}

// handleGenerateMusic handles text-to-music generation.
func handleGenerateMusic(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.Model == "" {
		return ErrorResponse("generate-music", "INVALID_INPUT", "missing required field: model"), nil
	}

	model, ok := findModel(input.Model)
	if !ok {
		return ErrorResponse("generate-music", "INVALID_MODEL", fmt.Sprintf("model not found: %s", input.Model)), nil
	}

	if model.Type != "text2music" {
		return ErrorResponse("generate-music", "INVALID_MODEL", fmt.Sprintf("model %s is type %s, not a music model", input.Model, model.Type)), nil
	}

	reqBody := buildSpeechRequestBody(input) // same pattern: prompt/text + options

	if input.Options != nil {
		for k, v := range input.Options {
			if _, exists := reqBody[k]; !exists {
				reqBody[k] = v
			}
		}
	}

	progress := &ProgressWriter{}

	result, err := executeGeneration(ctx, env.APIKey, model.Endpoint, reqBody, env.Timeout, env.Debug, progress)
	if err != nil {
		return ErrorResponse("generate-music", "API_ERROR", err.Error()), nil
	}

	if input.Download {
		result, err = downloadAudioResult(result, input, env)
		if err != nil {
			progress.Error(fmt.Sprintf("download failed: %v", err))
		}
	}

	return &Response{
		OK:     true,
		Action: "generate-music",
		Model:  input.Model,
		Result: result,
	}, nil
}

func buildSpeechRequestBody(input *Input) map[string]interface{} {
	body := make(map[string]interface{})

	// TTS models use "text", some use "prompt"
	if input.Text != "" {
		body["text"] = input.Text
	}
	if input.Prompt != "" {
		body["prompt"] = input.Prompt
	}
	if input.AudioURL != "" {
		body["audio_url"] = input.AudioURL
	}

	return body
}

func downloadAudioResult(result json.RawMessage, input *Input, env *Env) (json.RawMessage, error) {
	outputDir := input.OutputDir
	if outputDir == "" {
		outputDir = env.OutputDir
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(result, &parsed); err != nil {
		return result, err
	}

	// Try audio_url
	if url, ok := parsed["audio_url"].(string); ok && url != "" {
		localPath, err := DownloadFile(url, outputDir, input.Model)
		if err == nil {
			parsed["local_path"] = localPath
		}
	}

	// Try audio.url
	if audioObj, ok := parsed["audio"].(map[string]interface{}); ok {
		if url, ok := audioObj["url"].(string); ok && url != "" {
			localPath, err := DownloadFile(url, outputDir, input.Model)
			if err == nil {
				audioObj["local_path"] = localPath
				parsed["audio"] = audioObj
			}
		}
	}

	// Try top-level url
	if url, ok := parsed["url"].(string); ok && url != "" {
		if _, exists := parsed["local_path"]; !exists {
			localPath, err := DownloadFile(url, outputDir, input.Model)
			if err == nil {
				parsed["local_path"] = localPath
			}
		}
	}

	updated, err := json.Marshal(parsed)
	if err != nil {
		return result, err
	}
	return json.RawMessage(updated), nil
}
