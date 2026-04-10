// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// handlePing validates the API key with a lightweight request.
func handlePing(ctx context.Context, env *Env, input *Input) (*Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", falBaseURL+"/fast-sdxl", nil)
	if err != nil {
		return ErrorResponse("ping", "API_ERROR", fmt.Sprintf("failed to create request: %v", err)), nil
	}
	req.Header.Set("Authorization", "Key "+env.APIKey)

	resp, err := client.Do(req)
	if err != nil {
		return ErrorResponse("ping", "API_ERROR", fmt.Sprintf("failed to reach fal.ai: %v", err)), nil
	}
	resp.Body.Close()

	// A 200 or 422 (missing body) means the key is valid and the API is reachable.
	// A 401 means invalid key.
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrorResponse("ping", "AUTH_ERROR", "invalid API key"), nil
	}

	return SuccessResponse("ping", "", map[string]interface{}{
		"status":  "ok",
		"message": "fal.ai API is reachable and API key is valid",
	})
}

// handleListModels returns all registered models grouped by type.
func handleListModels(ctx context.Context, env *Env, input *Input) (*Response, error) {
	models := listAllModels()
	return SuccessResponse("list-models", "", models)
}

// handleCheckJob checks the status of an async job.
func handleCheckJob(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.ResponseURL == "" {
		return ErrorResponse("check-job", "INVALID_INPUT", "missing required field: response_url"), nil
	}

	status, err := checkJobStatus(ctx, env.APIKey, input.ResponseURL, env.Timeout)
	if err != nil {
		return ErrorResponse("check-job", "API_ERROR", err.Error()), nil
	}

	return SuccessResponse("check-job", "", status)
}

// handleGetJobResult fetches the result of a completed async job.
func handleGetJobResult(ctx context.Context, env *Env, input *Input) (*Response, error) {
	if input.ResponseURL == "" {
		return ErrorResponse("get-job-result", "INVALID_INPUT", "missing required field: response_url"), nil
	}

	result, err := getJobResult(ctx, env.APIKey, input.ResponseURL, env.Timeout)
	if err != nil {
		return ErrorResponse("get-job-result", "API_ERROR", err.Error()), nil
	}

	return &Response{
		OK:     true,
		Action: "get-job-result",
		Result: result,
	}, nil
}
