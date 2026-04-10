// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"encoding/json"
	"fmt"
)

// Input represents the JSON input read from stdin.
type Input struct {
	Action    string                 `json:"action"`
	Model     string                 `json:"model"`
	Prompt    string                 `json:"prompt"`
	ImageURL  string                 `json:"image_url"`
	ImageURLs []string               `json:"image_urls"`
	AudioURL  string                 `json:"audio_url"`
	VideoURL  string                 `json:"video_url"`
	Text      string                 `json:"text"`
	Options   map[string]interface{} `json:"options"`
	Download  bool                   `json:"download"`
	OutputDir string                 `json:"output_dir"`

	// For check-job / get-job-result
	ResponseURL string `json:"response_url"`
}

// HandlerFunc is the signature for action handlers.
type HandlerFunc func(ctx context.Context, env *Env, input *Input) (*Response, error)

// Env holds shared dependencies for handlers.
type Env struct {
	APIKey    string
	Debug     bool
	Timeout   int
	OutputDir string
}

// registry maps action names to handler functions.
var registry = map[string]HandlerFunc{
	"ping":           handlePing,
	"list-models":    handleListModels,
	"generate-image": handleGenerateImage,
	"generate-video": handleGenerateVideo,
	"generate-speech": handleGenerateSpeech,
	"generate-music": handleGenerateMusic,
	"transcribe":     handleTranscribe,
	"check-job":      handleCheckJob,
	"get-job-result": handleGetJobResult,
}

// Dispatch parses the input JSON and routes to the correct handler.
func Dispatch(ctx context.Context, env *Env, rawInput []byte) ([]byte, int) {
	var input Input
	if err := json.Unmarshal(rawInput, &input); err != nil {
		resp := ErrorResponse("", "INVALID_INPUT", fmt.Sprintf("failed to parse input JSON: %v", err))
		return mustMarshal(resp), 1
	}

	if input.Action == "" {
		resp := ErrorResponse("", "INVALID_INPUT", "missing required field: action")
		return mustMarshal(resp), 1
	}

	handler, ok := registry[input.Action]
	if !ok {
		resp := ErrorResponse(input.Action, "UNKNOWN_ACTION", fmt.Sprintf("unknown action: %s", input.Action))
		return mustMarshal(resp), 1
	}

	resp, err := handler(ctx, env, &input)
	if err != nil {
		resp = ErrorResponse(input.Action, "HANDLER_ERROR", err.Error())
		return mustMarshal(resp), 3
	}

	return mustMarshal(resp), 0
}

func mustMarshal(v interface{}) []byte {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		// Last resort: return a bare error JSON
		return []byte(`{"ok":false,"error":"failed to marshal response","code":"INTERNAL_ERROR"}`)
	}
	return data
}
