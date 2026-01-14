package response

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/anthropics/claude-elves/internal/claude"
)

// Handler defines the interface for response formatting
type Handler interface {
	// Name returns the handler identifier
	Name() string

	// FormatEvent formats a single streaming event
	FormatEvent(event *claude.Event) ([]byte, error)

	// FormatComplete formats the complete response
	FormatComplete(events []*claude.Event) ([]byte, error)

	// ContentType returns the HTTP content type
	ContentType() string
}

// Registry holds all registered response handlers
type Registry struct {
	handlers map[string]Handler
}

// NewRegistry creates a new handler registry with default handlers
func NewRegistry() *Registry {
	r := &Registry{
		handlers: make(map[string]Handler),
	}

	// Register default handlers
	r.Register(&DefaultHandler{})
	r.Register(&SlackHandler{})
	r.Register(&DiscordHandler{})
	r.Register(&LinearHandler{})
	r.Register(&MarkdownHandler{})

	return r
}

// Register adds a handler to the registry
func (r *Registry) Register(h Handler) {
	r.handlers[h.Name()] = h
}

// Get retrieves a handler by name
func (r *Registry) Get(name string) Handler {
	if h, ok := r.handlers[name]; ok {
		return h
	}
	return r.handlers["default"]
}

// List returns all registered handler names
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.handlers))
	for name := range r.handlers {
		names = append(names, name)
	}
	return names
}

// =============================================================================
// Default Handler - Standard JSON response
// =============================================================================

type DefaultHandler struct{}

func (h *DefaultHandler) Name() string { return "default" }

func (h *DefaultHandler) ContentType() string { return "application/json" }

func (h *DefaultHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	return json.Marshal(event)
}

func (h *DefaultHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	response := map[string]interface{}{
		"success":   true,
		"events":    events,
		"timestamp": time.Now(),
	}

	// Extract final content
	var content strings.Builder
	for _, e := range events {
		if e.Type == claude.EventAssistant {
			content.WriteString(e.Content)
		}
	}
	response["content"] = content.String()

	// Extract session ID
	for _, e := range events {
		if e.SessionID != "" {
			response["session_id"] = e.SessionID
			break
		}
	}

	return json.Marshal(response)
}

// =============================================================================
// Slack Handler - Slack message format
// =============================================================================

type SlackHandler struct{}

func (h *SlackHandler) Name() string { return "slack" }

func (h *SlackHandler) ContentType() string { return "application/json" }

func (h *SlackHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	block := map[string]interface{}{
		"type": "section",
		"text": map[string]string{
			"type": "mrkdwn",
			"text": event.Content,
		},
	}
	return json.Marshal(block)
}

func (h *SlackHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	var content strings.Builder
	var tools []string

	for _, e := range events {
		switch e.Type {
		case claude.EventAssistant:
			content.WriteString(e.Content)
		case claude.EventTool:
			tools = append(tools, e.ToolName)
		}
	}

	blocks := []map[string]interface{}{
		{
			"type": "section",
			"text": map[string]string{
				"type": "mrkdwn",
				"text": content.String(),
			},
		},
	}

	// Add tools context if any
	if len(tools) > 0 {
		blocks = append(blocks, map[string]interface{}{
			"type": "context",
			"elements": []map[string]string{
				{
					"type": "mrkdwn",
					"text": fmt.Sprintf(":wrench: Tools used: %s", strings.Join(tools, ", ")),
				},
			},
		})
	}

	response := map[string]interface{}{
		"blocks": blocks,
	}

	return json.Marshal(response)
}

// =============================================================================
// Discord Handler - Discord message format
// =============================================================================

type DiscordHandler struct{}

func (h *DiscordHandler) Name() string { return "discord" }

func (h *DiscordHandler) ContentType() string { return "application/json" }

func (h *DiscordHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	return json.Marshal(map[string]string{
		"content": event.Content,
	})
}

func (h *DiscordHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	var content strings.Builder
	var tools []string

	for _, e := range events {
		switch e.Type {
		case claude.EventAssistant:
			content.WriteString(e.Content)
		case claude.EventTool:
			tools = append(tools, e.ToolName)
		}
	}

	// Discord embed format
	embed := map[string]interface{}{
		"title":       "Claude Response",
		"description": content.String(),
		"color":       0x7C3AED, // Purple
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	if len(tools) > 0 {
		embed["footer"] = map[string]string{
			"text": fmt.Sprintf("Tools: %s", strings.Join(tools, ", ")),
		}
	}

	response := map[string]interface{}{
		"embeds": []map[string]interface{}{embed},
	}

	return json.Marshal(response)
}

// =============================================================================
// Linear Handler - Linear issue comment format
// =============================================================================

type LinearHandler struct{}

func (h *LinearHandler) Name() string { return "linear" }

func (h *LinearHandler) ContentType() string { return "application/json" }

func (h *LinearHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	return json.Marshal(map[string]string{
		"body": event.Content,
	})
}

func (h *LinearHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	var content strings.Builder

	for _, e := range events {
		if e.Type == claude.EventAssistant {
			content.WriteString(e.Content)
		}
	}

	response := map[string]string{
		"body": content.String(),
	}

	return json.Marshal(response)
}

// =============================================================================
// Markdown Handler - Plain markdown response
// =============================================================================

type MarkdownHandler struct{}

func (h *MarkdownHandler) Name() string { return "markdown" }

func (h *MarkdownHandler) ContentType() string { return "text/markdown" }

func (h *MarkdownHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	return []byte(event.Content), nil
}

func (h *MarkdownHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	var content strings.Builder

	for _, e := range events {
		switch e.Type {
		case claude.EventAssistant:
			content.WriteString(e.Content)
		case claude.EventTool:
			content.WriteString(fmt.Sprintf("\n\n> **Tool:** `%s`\n", e.ToolName))
		case claude.EventError:
			content.WriteString(fmt.Sprintf("\n\n**Error:** %s\n", e.Error))
		}
	}

	return []byte(content.String()), nil
}

// =============================================================================
// Custom Handler - User-defined response format via template
// =============================================================================

type CustomHandler struct {
	name        string
	contentType string
	template    string
}

func NewCustomHandler(name, contentType, template string) *CustomHandler {
	return &CustomHandler{
		name:        name,
		contentType: contentType,
		template:    template,
	}
}

func (h *CustomHandler) Name() string { return h.name }

func (h *CustomHandler) ContentType() string { return h.contentType }

func (h *CustomHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	// Simple template replacement
	result := h.template
	result = strings.ReplaceAll(result, "{{content}}", event.Content)
	result = strings.ReplaceAll(result, "{{type}}", string(event.Type))
	result = strings.ReplaceAll(result, "{{tool_name}}", event.ToolName)
	return []byte(result), nil
}

func (h *CustomHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	var content strings.Builder
	for _, e := range events {
		if e.Type == claude.EventAssistant {
			content.WriteString(e.Content)
		}
	}

	result := h.template
	result = strings.ReplaceAll(result, "{{content}}", content.String())
	return []byte(result), nil
}
