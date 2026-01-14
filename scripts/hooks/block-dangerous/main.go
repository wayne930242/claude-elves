// Hook script: Block dangerous bash commands
//
// Build: go build -o block-dangerous ./scripts/hooks/block-dangerous
// Usage: Set command path in .claude/settings.json hooks configuration
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
)

type HookInput struct {
	Event     string                 `json:"event"`
	ToolName  string                 `json:"tool_name"`
	ToolInput map[string]interface{} `json:"tool_input"`
	SessionID string                 `json:"session_id"`
}

type HookOutput struct {
	Continue   bool   `json:"continue"`
	Decision   string `json:"decision,omitempty"`
	StopReason string `json:"stopReason,omitempty"`
}

var dangerousPatterns = []string{
	`rm\s+(-rf?|--recursive)\s+/`,
	`rm\s+-rf?\s+~`,
	`mkfs\.`,
	`dd\s+if=.*of=/dev`,
	`>\s*/dev/sd`,
	`chmod\s+777\s+/`,
	`curl.*\|\s*(ba)?sh`,
	`wget.*\|\s*(ba)?sh`,
	`:\(\)\{\s*:\|:&\s*\};:`,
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

	// Only check Bash commands
	if input.ToolName != "Bash" {
		output(&HookOutput{Continue: true})
		return
	}

	// Get command from tool input
	command, _ := input.ToolInput["command"].(string)
	if command == "" {
		output(&HookOutput{Continue: true})
		return
	}

	// Check against dangerous patterns
	for _, pattern := range dangerousPatterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			continue
		}
		if re.MatchString(command) {
			output(&HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: fmt.Sprintf("Dangerous command blocked: %s", pattern),
			})
			return
		}
	}

	output(&HookOutput{Continue: true})
}

func output(o *HookOutput) {
	json.NewEncoder(os.Stdout).Encode(o)
}
