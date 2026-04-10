// Copyright (c) 2026 karamble
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/karamble/claude-skill-falai/internal/cli"
	"github.com/karamble/claude-skill-falai/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		resp := cli.ErrorResponse("", "CONFIG_ERROR", err.Error())
		data, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Fprintln(os.Stdout, string(data))
		os.Exit(2)
	}

	// Read JSON from stdin
	rawInput, err := io.ReadAll(os.Stdin)
	if err != nil {
		resp := cli.ErrorResponse("", "INPUT_ERROR", fmt.Sprintf("failed to read stdin: %v", err))
		data, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Fprintln(os.Stdout, string(data))
		os.Exit(1)
	}

	if len(rawInput) == 0 {
		resp := cli.ErrorResponse("", "INPUT_ERROR", "no input received on stdin")
		data, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Fprintln(os.Stdout, string(data))
		os.Exit(1)
	}

	// Build environment
	env := &cli.Env{
		APIKey:    cfg.APIKey,
		Debug:     cfg.Debug,
		Timeout:   cfg.Timeout,
		OutputDir: cfg.DefaultOutputDir,
	}

	// Dispatch the action
	ctx := context.Background()
	output, exitCode := cli.Dispatch(ctx, env, rawInput)

	fmt.Fprintln(os.Stdout, string(output))
	os.Exit(exitCode)
}
