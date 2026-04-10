// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import (
	"encoding/json"
	"fmt"
	"os"
)

// ProgressWriter writes structured JSON progress lines to stderr.
type ProgressWriter struct{}

// ProgressEvent represents a progress update line.
type ProgressEvent struct {
	Type       string `json:"type"`
	Status     string `json:"status,omitempty"`
	Position   int    `json:"position,omitempty"`
	ETASeconds int    `json:"eta_seconds,omitempty"`
	Message    string `json:"message,omitempty"`
}

func (p *ProgressWriter) Write(event ProgressEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}
	fmt.Fprintln(os.Stderr, string(data))
}

func (p *ProgressWriter) Queue(position, eta int) {
	p.Write(ProgressEvent{
		Type:       "queue",
		Position:   position,
		ETASeconds: eta,
	})
}

func (p *ProgressWriter) Status(status string) {
	p.Write(ProgressEvent{
		Type:   "progress",
		Status: status,
	})
}

func (p *ProgressWriter) Log(message string) {
	p.Write(ProgressEvent{
		Type:    "log",
		Message: message,
	})
}

func (p *ProgressWriter) Error(message string) {
	p.Write(ProgressEvent{
		Type:    "error",
		Message: message,
	})
}
