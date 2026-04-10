// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"
)

// handleTranscribe handles audio-to-text transcription.
func handleTranscribe(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.Model == "" {
		return ErrorResponse("transcribe", "INVALID_INPUT", "missing required field: model"), nil
	}

	model, ok := findModel(input.Model)
	if !ok {
		return ErrorResponse("transcribe", "INVALID_MODEL", fmt.Sprintf("model not found: %s", input.Model)), nil
	}

	if model.Type != "audio2text" {
		return ErrorResponse("transcribe", "INVALID_MODEL", fmt.Sprintf("model %s is type %s, not a transcription model", input.Model, model.Type)), nil
	}

	reqBody := make(map[string]interface{})
	if input.AudioURL != "" {
		reqBody["audio_url"] = input.AudioURL
	}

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
		return ErrorResponse("transcribe", "API_ERROR", err.Error()), nil
	}

	return &Response{
		OK:     true,
		Action: "transcribe",
		Model:  input.Model,
		Result: result,
	}, nil
}
