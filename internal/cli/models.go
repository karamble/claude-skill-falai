// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"github.com/karamble/braibot/pkg/fal"
)

// allModelTypes lists every model type category used in the fal registry.
var allModelTypes = []string{
	"text2image",
	"image2image",
	"text2video",
	"image2video",
	"text2speech",
	"text2music",
	"audio2audio",
	"audio2text",
	"video2video",
	"video2audio",
	"multi2video",
}

// findModel looks up a model by name across all type categories.
func findModel(name string) (fal.Model, bool) {
	for _, modelType := range allModelTypes {
		if models, ok := fal.GetModels(modelType); ok {
			if m, exists := models[name]; exists {
				return m, true
			}
		}
	}
	return fal.Model{}, false
}

// ModelInfo is the JSON-friendly representation of a model.
type ModelInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// listAllModels returns all registered models grouped by type.
func listAllModels() map[string][]ModelInfo {
	result := make(map[string][]ModelInfo)
	for _, modelType := range allModelTypes {
		if models, ok := fal.GetModels(modelType); ok {
			for _, m := range models {
				result[modelType] = append(result[modelType], ModelInfo{
					Name:        m.Name,
					Description: m.Description,
					Type:        m.Type,
				})
			}
		}
	}
	return result
}
