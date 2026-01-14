// Hook script: Auto-approve specific permission patterns
//
// Build: go build -o auto-approve ./scripts/hooks/auto-approve
// Usage: Set command path in .claude/settings.json hooks configuration
//
// Environment variables:
//   AUTO_APPROVE_PATTERNS - Comma-separated regex patterns (e.g., "Read.*,Glob,Grep")
package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
)

type HookInput struct {
	Event    string `json:"event"`
	ToolName string `json:"tool_name"`
}

type HookOutput struct {
	Continue           bool   `json:"continue"`
	PermissionDecision string `json:"permissionDecision,omitempty"`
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

	// Only handle permission requests
	if input.Event != "PermissionRequest" {
		output(&HookOutput{Continue: true})
		return
	}

	// Get patterns from environment
	patternsStr := os.Getenv("AUTO_APPROVE_PATTERNS")
	if patternsStr == "" {
		output(&HookOutput{Continue: true})
		return
	}

	patterns := strings.Split(patternsStr, ",")

	// Check if tool matches any pattern
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}

		// Try regex match
		re, err := regexp.Compile("^" + pattern + "$")
		if err != nil {
			// Invalid regex, try exact match
			if pattern == input.ToolName {
				output(&HookOutput{
					Continue:           true,
					PermissionDecision: "allow",
				})
				return
			}
			continue
		}

		if re.MatchString(input.ToolName) {
			output(&HookOutput{
				Continue:           true,
				PermissionDecision: "allow",
			})
			return
		}
	}

	// No match, let user decide
	output(&HookOutput{Continue: true})
}

func output(o *HookOutput) {
	json.NewEncoder(os.Stdout).Encode(o)
}
