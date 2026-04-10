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

// handleGenerateVideo handles text-to-video and image-to-video generation.
func handleGenerateVideo(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.Model == "" {
		return ErrorResponse("generate-video", "INVALID_INPUT", "missing required field: model"), nil
	}

	model, ok := findModel(input.Model)
	if !ok {
		return ErrorResponse("generate-video", "INVALID_MODEL", fmt.Sprintf("model not found: %s", input.Model)), nil
	}

	if !strings.Contains(model.Type, "video") {
		return ErrorResponse("generate-video", "INVALID_MODEL", fmt.Sprintf("model %s is type %s, not a video model", input.Model, model.Type)), nil
	}

	reqBody := buildVideoRequestBody(input)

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
		return ErrorResponse("generate-video", "API_ERROR", err.Error()), nil
	}

	if input.Download {
		result, err = downloadVideoResult(result, input, env)
		if err != nil {
			progress.Error(fmt.Sprintf("download failed: %v", err))
		}
	}

	return &Response{
		OK:     true,
		Action: "generate-video",
		Model:  input.Model,
		Result: result,
	}, nil
}

func buildVideoRequestBody(input *Input) map[string]interface{} {
	body := make(map[string]interface{})

	if input.Prompt != "" {
		body["prompt"] = input.Prompt
	}
	if input.ImageURL != "" {
		body["image_url"] = input.ImageURL
	}
	if input.VideoURL != "" {
		body["video_url"] = input.VideoURL
	}

	return body
}

func downloadVideoResult(result json.RawMessage, input *Input, env *Env) (json.RawMessage, error) {
	outputDir := input.OutputDir
	if outputDir == "" {
		outputDir = env.OutputDir
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(result, &parsed); err != nil {
		return result, err
	}

	// Try video.url
	if videoObj, ok := parsed["video"].(map[string]interface{}); ok {
		if url, ok := videoObj["url"].(string); ok && url != "" {
			localPath, err := DownloadFile(url, outputDir, input.Model)
			if err == nil {
				videoObj["local_path"] = localPath
				parsed["video"] = videoObj
			}
		}
	}

	// Try top-level url
	if url, ok := parsed["url"].(string); ok && url != "" {
		localPath, err := DownloadFile(url, outputDir, input.Model)
		if err == nil {
			parsed["local_path"] = localPath
		}
	}

	// Try video_url
	if url, ok := parsed["video_url"].(string); ok && url != "" {
		localPath, err := DownloadFile(url, outputDir, input.Model)
		if err == nil {
			parsed["local_path"] = localPath
		}
	}

	updated, err := json.Marshal(parsed)
	if err != nil {
		return result, err
	}
	return json.RawMessage(updated), nil
}
