// Hook script: Allow only specific tools
//
// Build: go build -o allow-tools ./scripts/hooks/allow-tools
// Usage: Set command path in .claude/settings.json hooks configuration
//
// Environment variables:
//   ALLOWED_TOOLS - Comma-separated list of allowed tools (default: Read,Write,Glob,Grep)
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type HookInput struct {
	Event     string `json:"event"`
	ToolName  string `json:"tool_name"`
	SessionID string `json:"session_id"`
}

type HookOutput struct {
	Continue   bool   `json:"continue"`
	Decision   string `json:"decision,omitempty"`
	StopReason string `json:"stopReason,omitempty"`
}

func main() {
	// Parse input from environment
	inputJSON := os.Getenv("HOOK_INPUT")
	if inputJSON == "" {
		output(&HookOutput{Continue: true})
		return
	}

	var input HookInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		output(&HookOutput{Continue: true})
		return
	}

	// Get allowed tools from environment
	allowedStr := os.Getenv("ALLOWED_TOOLS")
	if allowedStr == "" {
		allowedStr = "Read,Write,Glob,Grep"
	}

	allowed := make(map[string]bool)
	for _, tool := range strings.Split(allowedStr, ",") {
		allowed[strings.TrimSpace(tool)] = true
	}

	// Check if tool is allowed
	if allowed[input.ToolName] {
		output(&HookOutput{Continue: true})
	} else {
		output(&HookOutput{
			Continue:   false,
			Decision:   "block",
			StopReason: fmt.Sprintf("Tool not allowed: %s", input.ToolName),
		})
	}
}

func output(o *HookOutput) {
	json.NewEncoder(os.Stdout).Encode(o)
}
