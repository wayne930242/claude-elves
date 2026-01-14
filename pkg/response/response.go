// Package response provides public interfaces for creating custom response handlers.
//
// Response handlers format Claude's output for different destinations
// (Slack, Discord, webhooks, etc.).
//
// Example:
//
//	type MyHandler struct{}
//
//	func (h *MyHandler) Name() string { return "my-handler" }
//	func (h *MyHandler) ContentType() string { return "application/json" }
//	func (h *MyHandler) FormatEvent(event *Event) ([]byte, error) { ... }
//	func (h *MyHandler) FormatComplete(events []*Event) ([]byte, error) { ... }
//
//	server := elves.New(
//	    elves.WithResponseHandler(&MyHandler{}),
//	)
package response

import (
	"github.com/anthropics/claude-elves/internal/claude"
	"github.com/anthropics/claude-elves/internal/response"
)

// Re-export types from internal for public use
type (
	// Handler defines the interface for response formatting
	Handler = response.Handler

	// Event represents a Claude streaming event
	Event = claude.Event

	// EventType represents the type of streaming event
	EventType = claude.EventType
)

// Event types
const (
	EventAssistant  EventType = claude.EventAssistant
	EventTool       EventType = claude.EventTool
	EventToolResult EventType = claude.EventToolResult
	EventThinking   EventType = claude.EventThinking
	EventError      EventType = claude.EventError
	EventEnd        EventType = claude.EventEnd
	EventInit       EventType = claude.EventInit
	EventSystemMsg  EventType = claude.EventSystemMsg
)

// BaseHandler provides a base implementation for response handlers
type BaseHandler struct {
	name        string
	contentType string
}

// NewBaseHandler creates a new base handler
func NewBaseHandler(name, contentType string) *BaseHandler {
	return &BaseHandler{
		name:        name,
		contentType: contentType,
	}
}

// Name returns the handler name
func (h *BaseHandler) Name() string {
	return h.name
}

// ContentType returns the HTTP content type
func (h *BaseHandler) ContentType() string {
	return h.contentType
}

// ExtractContent extracts all assistant text from events
func ExtractContent(events []*Event) string {
	var content string
	for _, e := range events {
		if e.Type == EventAssistant {
			content += e.Content
		}
	}
	return content
}

// ExtractTools extracts all tool names from events
func ExtractTools(events []*Event) []string {
	var tools []string
	for _, e := range events {
		if e.Type == EventTool {
			tools = append(tools, e.ToolName)
		}
	}
	return tools
}

// ExtractSessionID extracts the session ID from events
func ExtractSessionID(events []*Event) string {
	for _, e := range events {
		if e.SessionID != "" {
			return e.SessionID
		}
	}
	return ""
}

// ExtractErrors extracts all error messages from events
func ExtractErrors(events []*Event) []string {
	var errors []string
	for _, e := range events {
		if e.Type == EventError && e.Error != "" {
			errors = append(errors, e.Error)
		}
	}
	return errors
}
