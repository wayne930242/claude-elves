package claude

import (
	"time"
)

// EventType represents the type of streaming event
type EventType string

const (
	EventAssistant  EventType = "assistant"
	EventTool       EventType = "tool"
	EventToolResult EventType = "tool_result"
	EventThinking   EventType = "thinking"
	EventError      EventType = "error"
	EventEnd        EventType = "end"
	EventInit       EventType = "init"
	EventSystemMsg  EventType = "system"
)

// Event represents a streaming event from Claude
type Event struct {
	Type      EventType              `json:"type"`
	SessionID string                 `json:"session_id,omitempty"`
	Content   string                 `json:"content,omitempty"`
	ToolName  string                 `json:"tool_name,omitempty"`
	ToolInput map[string]interface{} `json:"tool_input,omitempty"`
	ToolOutput interface{}           `json:"tool_output,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Error     string                 `json:"error,omitempty"`
}

// ExecuteOptions contains options for executing Claude
type ExecuteOptions struct {
	Prompt          string
	SessionID       string // For resuming sessions
	SystemPrompt    string
	AllowedTools    []string
	MCPConfig       string
	Environment     map[string]string
	Files           []string
	Continue        bool // Use --continue flag
}
