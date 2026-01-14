// Hook script: Send webhook notification on session events
//
// Build: go build -o notify-webhook ./scripts/hooks/notify-webhook
// Usage: Set command path in .claude/settings.json hooks configuration
//
// Environment variables:
//   WEBHOOK_URL - Webhook URL to POST notifications
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

type HookInput struct {
	Event     string `json:"event"`
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
}

type HookOutput struct {
	Continue bool `json:"continue"`
}

type WebhookPayload struct {
	Event     string `json:"event"`
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt,omitempty"`
	Timestamp string `json:"timestamp"`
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

	// Only notify on session events
	if input.Event != "SessionStart" && input.Event != "SessionEnd" {
		output(&HookOutput{Continue: true})
		return
	}

	// Get webhook URL
	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		output(&HookOutput{Continue: true})
		return
	}

	// Build payload
	payload := WebhookPayload{
		Event:     input.Event,
		SessionID: input.SessionID,
		Timestamp: time.Now().Format(time.RFC3339),
	}
	if input.Event == "SessionStart" && len(input.Prompt) > 200 {
		payload.Prompt = input.Prompt[:200] + "..."
	} else {
		payload.Prompt = input.Prompt
	}

	// Send webhook (async, don't block)
	go func() {
		data, _ := json.Marshal(payload)
		client := &http.Client{Timeout: 5 * time.Second}
		client.Post(webhookURL, "application/json", bytes.NewReader(data))
	}()

	// Always continue
	output(&HookOutput{Continue: true})
}

func output(o *HookOutput) {
	json.NewEncoder(os.Stdout).Encode(o)
}
