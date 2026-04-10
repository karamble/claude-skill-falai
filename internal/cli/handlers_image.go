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

// handleGenerateImage handles text-to-image and image-to-image generation.
func handleGenerateImage(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.Model == "" {
		return ErrorResponse("generate-image", "INVALID_INPUT", "missing required field: model"), nil
	}

	model, ok := findModel(input.Model)
	if !ok {
		return ErrorResponse("generate-image", "INVALID_MODEL", fmt.Sprintf("model not found: %s", input.Model)), nil
	}

	// Validate the model type is image-related
	if !strings.HasSuffix(model.Type, "image") && !strings.HasPrefix(model.Type, "image") {
		return ErrorResponse("generate-image", "INVALID_MODEL", fmt.Sprintf("model %s is type %s, not an image model", input.Model, model.Type)), nil
	}

	// Build request body
	reqBody := buildImageRequestBody(input)

	// Merge model-specific options
	if input.Options != nil {
		for k, v := range input.Options {
			if _, exists := reqBody[k]; !exists {
				reqBody[k] = v
			}
		}
	}

	progress := &ProgressWriter{}

	// Execute generation
	result, err := executeGeneration(ctx, env.APIKey, model.Endpoint, reqBody, env.Timeout, env.Debug, progress)
	if err != nil {
		return ErrorResponse("generate-image", "API_ERROR", err.Error()), nil
	}

	// Handle downloads if requested
	if input.Download {
		result, err = downloadImageResults(result, input, env)
		if err != nil {
			// Non-fatal: return the result with a warning
			progress.Error(fmt.Sprintf("download failed: %v", err))
		}
	}

	return &Response{
		OK:     true,
		Action: "generate-image",
		Model:  input.Model,
		Result: result,
	}, nil
}

// buildImageRequestBody builds the fal.ai request body from the CLI input.
func buildImageRequestBody(input *Input) map[string]interface{} {
	body := make(map[string]interface{})

	if input.Prompt != "" {
		body["prompt"] = input.Prompt
	}
	if input.ImageURL != "" {
		body["image_url"] = input.ImageURL
	}
	if len(input.ImageURLs) > 0 {
		body["image_urls"] = input.ImageURLs
	}

	return body
}

// downloadImageResults attempts to download image URLs from the result.
func downloadImageResults(result json.RawMessage, input *Input, env *Env) (json.RawMessage, error) {
	outputDir := input.OutputDir
	if outputDir == "" {
		outputDir = env.OutputDir
	}

	// Parse the result to find image URLs
	var parsed map[string]interface{}
	if err := json.Unmarshal(result, &parsed); err != nil {
		return result, err
	}

	// Handle images array
	if images, ok := parsed["images"].([]interface{}); ok {
		for i, img := range images {
			if imgMap, ok := img.(map[string]interface{}); ok {
				if url, ok := imgMap["url"].(string); ok && url != "" {
					localPath, err := DownloadFile(url, outputDir, input.Model)
					if err == nil {
						imgMap["local_path"] = localPath
						images[i] = imgMap
					}
				}
			}
		}
		parsed["images"] = images
	}

	// Handle single image
	if imgObj, ok := parsed["image"].(map[string]interface{}); ok {
		if url, ok := imgObj["url"].(string); ok && url != "" {
			localPath, err := DownloadFile(url, outputDir, input.Model)
			if err == nil {
				imgObj["local_path"] = localPath
				parsed["image"] = imgObj
			}
		}
	}

	updated, err := json.Marshal(parsed)
	if err != nil {
		return result, err
	}
	return json.RawMessage(updated), nil
}
