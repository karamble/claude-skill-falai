// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	falBaseURL    = "https://queue.fal.run/fal-ai"
	pollInterval  = 5 * time.Second
)

// queueResponse is the initial response from fal.ai when submitting a job.
type queueResponse struct {
	ResponseURL string `json:"response_url"`
	QueueID     string `json:"queue_id"`
	Status      string `json:"status"`
	Position    int    `json:"position"`
	ETA         int    `json:"eta"`
}

// statusResponse is the response from polling the job status.
type statusResponse struct {
	Status      string `json:"status"`
	ResponseURL string `json:"response_url"`
	Position    int    `json:"position"`
	ETA         int    `json:"eta"`
	Logs        []struct {
		Message string `json:"message"`
	} `json:"logs"`
}

// JobStatus represents the status of an async job.
type JobStatus struct {
	Status   string `json:"status"`
	Position int    `json:"position,omitempty"`
	ETA      int    `json:"eta,omitempty"`
}

// executeGeneration submits a generation request to fal.ai and polls until completion.
// It returns the raw JSON response body from the completed job.
func executeGeneration(ctx context.Context, apiKey string, endpoint string, body map[string]interface{}, timeout int, debug bool, progress *ProgressWriter) (json.RawMessage, error) {
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	// Build full URL
	var fullURL string
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		fullURL = endpoint
	} else {
		fullURL = falBaseURL + endpoint
	}

	if debug {
		fmt.Fprintf(os.Stderr, "DEBUG: POST %s\n", fullURL)
	}

	// 1. Submit the job
	reqBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Key "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to submit job: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("submit failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// 2. Parse queue response
	var qResp queueResponse
	if err := json.Unmarshal(respBody, &qResp); err != nil {
		return nil, fmt.Errorf("failed to parse queue response: %w", err)
	}

	if qResp.ResponseURL == "" {
		return nil, fmt.Errorf("queue response did not contain a response URL")
	}

	if progress != nil {
		progress.Queue(qResp.Position, qResp.ETA)
	}

	// 3. Poll for completion
	statusURL := qResp.ResponseURL + "/status?logs=1"
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pollInterval):
		}

		status, err := pollStatus(ctx, client, apiKey, statusURL, debug)
		if err != nil {
			return nil, fmt.Errorf("status poll failed: %w", err)
		}

		if progress != nil {
			for _, log := range status.Logs {
				progress.Log(log.Message)
			}
		}

		switch status.Status {
		case "COMPLETED":
			if progress != nil {
				progress.Status("COMPLETED")
			}
			// 4. Fetch the final result
			return fetchResult(ctx, client, apiKey, qResp.ResponseURL, debug)

		case "FAILED":
			return nil, fmt.Errorf("job failed")

		case "IN_QUEUE":
			if progress != nil {
				progress.Queue(status.Position, status.ETA)
			}

		case "IN_PROGRESS":
			if progress != nil {
				progress.Status("IN_PROGRESS")
			}
		}
	}
}

// pollStatus checks the current status of a queued job.
func pollStatus(ctx context.Context, client *http.Client, apiKey, statusURL string, debug bool) (*statusResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", statusURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Key "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if debug {
		fmt.Fprintf(os.Stderr, "DEBUG: status response: %s\n", string(body))
	}

	var status statusResponse
	if err := json.Unmarshal(body, &status); err != nil {
		return nil, fmt.Errorf("failed to parse status: %w", err)
	}

	return &status, nil
}

// fetchResult retrieves the final result from a completed job.
func fetchResult(ctx context.Context, client *http.Client, apiKey, responseURL string, debug bool) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", responseURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Key "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch result: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read result: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("result fetch failed with status %d: %s", resp.StatusCode, string(body))
	}

	if debug {
		fmt.Fprintf(os.Stderr, "DEBUG: result body: %s\n", string(body))
	}

	return json.RawMessage(body), nil
}

// checkJobStatus checks the status of an existing job by its response URL.
func checkJobStatus(ctx context.Context, apiKey, responseURL string, timeout int) (*JobStatus, error) {
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	statusURL := responseURL + "/status"
	req, err := http.NewRequestWithContext(ctx, "GET", statusURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Key "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to check status: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("job not found (may have expired)")
	}

	var status JobStatus
	if err := json.Unmarshal(body, &status); err != nil {
		return nil, fmt.Errorf("failed to parse status: %w", err)
	}

	return &status, nil
}

// getJobResult fetches the result of a completed job.
func getJobResult(ctx context.Context, apiKey, responseURL string, timeout int) (json.RawMessage, error) {
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}
	return fetchResult(ctx, client, apiKey, responseURL, false)
}
