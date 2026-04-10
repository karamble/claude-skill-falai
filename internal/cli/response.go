// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package cli

import "encoding/json"

// Response is the uniform JSON envelope written to stdout.
type Response struct {
	OK     bool            `json:"ok"`
	Action string          `json:"action,omitempty"`
	Model  string          `json:"model,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
	Code   string          `json:"code,omitempty"`
}

// SuccessResponse creates a successful response envelope.
func SuccessResponse(action, model string, result interface{}) (*Response, error) {
	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	return &Response{
		OK:     true,
		Action: action,
		Model:  model,
		Result: data,
	}, nil
}

// ErrorResponse creates an error response envelope.
func ErrorResponse(action, code, message string) *Response {
	return &Response{
		OK:     false,
		Action: action,
		Error:  message,
		Code:   code,
	}
}
