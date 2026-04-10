// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DownloadFile downloads a URL to the given directory and returns the local path.
func DownloadFile(url, outputDir, modelName string) (string, error) {
	if outputDir == "" {
		outputDir = "."
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	ext := guessExtension(resp.Header.Get("Content-Type"), url)
	safeName := strings.ReplaceAll(modelName, "/", "-")
	filename := fmt.Sprintf("%s-%d%s", safeName, time.Now().Unix(), ext)
	localPath := filepath.Join(outputDir, filename)

	f, err := os.Create(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return localPath, nil
}

func guessExtension(contentType, url string) string {
	switch {
	case strings.Contains(contentType, "image/png"):
		return ".png"
	case strings.Contains(contentType, "image/jpeg"):
		return ".jpg"
	case strings.Contains(contentType, "image/webp"):
		return ".webp"
	case strings.Contains(contentType, "image/svg+xml"):
		return ".svg"
	case strings.Contains(contentType, "video/mp4"):
		return ".mp4"
	case strings.Contains(contentType, "video/webm"):
		return ".webm"
	case strings.Contains(contentType, "audio/mpeg"):
		return ".mp3"
	case strings.Contains(contentType, "audio/wav"):
		return ".wav"
	case strings.Contains(contentType, "audio/ogg"):
		return ".ogg"
	case strings.Contains(contentType, "audio/flac"):
		return ".flac"
	}

	// Try extension from URL
	if idx := strings.LastIndex(url, "."); idx != -1 {
		ext := url[idx:]
		if qIdx := strings.Index(ext, "?"); qIdx != -1 {
			ext = ext[:qIdx]
		}
		if len(ext) <= 5 {
			return ext
		}
	}

	return ".bin"
}
