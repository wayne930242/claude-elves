// Hook script: Log all tool usage to file
//
// Build: go build -o log-tools ./scripts/hooks/log-tools
// Usage: Set command path in .claude/settings.json hooks configuration
//
// Environment variables:
//   HOOK_LOG_FILE - Path to log file (default: /tmp/claude-tools.log)
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type HookInput struct {
	Event     string                 `json:"event"`
	ToolName  string                 `json:"tool_name"`
	ToolInput map[string]interface{} `json:"tool_input"`
	SessionID string                 `json:"session_id"`
}

type HookOutput struct {
	Continue bool `json:"continue"`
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

	// Get log file path
	logFile := os.Getenv("HOOK_LOG_FILE")
	if logFile == "" {
		logFile = "/tmp/claude-tools.log"
	}

	// Open log file (append mode)
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		timestamp := time.Now().Format(time.RFC3339)
		logLine := fmt.Sprintf("[%s] [%s] %s: %s\n",
			timestamp, input.SessionID, input.Event, input.ToolName)
		f.WriteString(logLine)
	}

	// Always continue
	output(&HookOutput{Continue: true})
}

func output(o *HookOutput) {
	json.NewEncoder(os.Stdout).Encode(o)
}
