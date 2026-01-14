package response

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/claude-elves/internal/claude"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	// Check default handlers are registered
	expectedHandlers := []string{"default", "slack", "discord", "linear", "markdown"}

	for _, name := range expectedHandlers {
		if r.Get(name) == nil {
			t.Errorf("Expected handler '%s' to be registered", name)
		}
	}
}

func TestRegistry_Register(t *testing.T) {
	r := NewRegistry()

	r.Register(&customTestHandler{name: "custom"})

	handler := r.Get("custom")
	if handler == nil {
		t.Error("Expected custom handler to be registered")
	}

	if handler.Name() != "custom" {
		t.Errorf("Expected handler name 'custom', got '%s'", handler.Name())
	}
}

func TestRegistry_Get_Fallback(t *testing.T) {
	r := NewRegistry()

	// Unknown handler should return default
	handler := r.Get("unknown")
	if handler.Name() != "default" {
		t.Errorf("Expected fallback to 'default', got '%s'", handler.Name())
	}
}

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()

	handlers := r.List()
	if len(handlers) < 5 {
		t.Errorf("Expected at least 5 handlers, got %d", len(handlers))
	}
}

// DefaultHandler tests

func TestDefaultHandler_FormatEvent(t *testing.T) {
	h := &DefaultHandler{}

	event := &claude.Event{
		Type:      claude.EventAssistant,
		Content:   "Hello, world!",
		Timestamp: time.Now(),
	}

	data, err := h.FormatEvent(event)
	if err != nil {
		t.Errorf("FormatEvent failed: %v", err)
	}

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	if result["type"] != "assistant" {
		t.Errorf("Expected type 'assistant', got '%v'", result["type"])
	}

	if result["content"] != "Hello, world!" {
		t.Errorf("Expected content 'Hello, world!', got '%v'", result["content"])
	}
}

func TestDefaultHandler_FormatComplete(t *testing.T) {
	h := &DefaultHandler{}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "Hello, "},
		{Type: claude.EventAssistant, Content: "world!"},
		{Type: claude.EventEnd, SessionID: "test-session"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	if result["success"] != true {
		t.Error("Expected success to be true")
	}

	if result["content"] != "Hello, world!" {
		t.Errorf("Expected content 'Hello, world!', got '%v'", result["content"])
	}

	if result["session_id"] != "test-session" {
		t.Errorf("Expected session_id 'test-session', got '%v'", result["session_id"])
	}
}

func TestDefaultHandler_ContentType(t *testing.T) {
	h := &DefaultHandler{}
	if h.ContentType() != "application/json" {
		t.Errorf("Expected 'application/json', got '%s'", h.ContentType())
	}
}

// SlackHandler tests

func TestSlackHandler_FormatComplete(t *testing.T) {
	h := &SlackHandler{}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "Test message"},
		{Type: claude.EventTool, ToolName: "Bash"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	blocks, ok := result["blocks"].([]interface{})
	if !ok {
		t.Error("Expected blocks array")
	}

	if len(blocks) < 1 {
		t.Error("Expected at least 1 block")
	}
}

// DiscordHandler tests

func TestDiscordHandler_FormatComplete(t *testing.T) {
	h := &DiscordHandler{}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "Test message"},
		{Type: claude.EventTool, ToolName: "Read"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	var result map[string]interface{}
	json.Unmarshal(data, &result)

	embeds, ok := result["embeds"].([]interface{})
	if !ok {
		t.Error("Expected embeds array")
	}

	if len(embeds) != 1 {
		t.Error("Expected 1 embed")
	}

	embed := embeds[0].(map[string]interface{})
	if embed["description"] != "Test message" {
		t.Errorf("Expected description 'Test message', got '%v'", embed["description"])
	}
}

// LinearHandler tests

func TestLinearHandler_FormatComplete(t *testing.T) {
	h := &LinearHandler{}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "Linear comment body"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	var result map[string]string
	json.Unmarshal(data, &result)

	if result["body"] != "Linear comment body" {
		t.Errorf("Expected body 'Linear comment body', got '%s'", result["body"])
	}
}

// MarkdownHandler tests

func TestMarkdownHandler_FormatComplete(t *testing.T) {
	h := &MarkdownHandler{}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "# Header\n"},
		{Type: claude.EventTool, ToolName: "Bash"},
		{Type: claude.EventAssistant, Content: "Some text"},
		{Type: claude.EventError, Error: "Something went wrong"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	result := string(data)

	if !strings.Contains(result, "# Header") {
		t.Error("Expected markdown header")
	}

	if !strings.Contains(result, "Tool:") {
		t.Error("Expected tool mention")
	}

	if !strings.Contains(result, "Error:") {
		t.Error("Expected error mention")
	}
}

func TestMarkdownHandler_ContentType(t *testing.T) {
	h := &MarkdownHandler{}
	if h.ContentType() != "text/markdown" {
		t.Errorf("Expected 'text/markdown', got '%s'", h.ContentType())
	}
}

// CustomHandler tests

func TestCustomHandler(t *testing.T) {
	h := NewCustomHandler("my-handler", "text/plain", "Response: {{content}}")

	if h.Name() != "my-handler" {
		t.Errorf("Expected name 'my-handler', got '%s'", h.Name())
	}

	if h.ContentType() != "text/plain" {
		t.Errorf("Expected 'text/plain', got '%s'", h.ContentType())
	}

	events := []*claude.Event{
		{Type: claude.EventAssistant, Content: "Hello"},
	}

	data, err := h.FormatComplete(events)
	if err != nil {
		t.Errorf("FormatComplete failed: %v", err)
	}

	if string(data) != "Response: Hello" {
		t.Errorf("Expected 'Response: Hello', got '%s'", string(data))
	}
}

func TestCustomHandler_FormatEvent(t *testing.T) {
	h := NewCustomHandler("test", "text/plain", "[{{type}}] {{content}}")

	event := &claude.Event{
		Type:    claude.EventAssistant,
		Content: "test content",
	}

	data, err := h.FormatEvent(event)
	if err != nil {
		t.Errorf("FormatEvent failed: %v", err)
	}

	if string(data) != "[assistant] test content" {
		t.Errorf("Expected '[assistant] test content', got '%s'", string(data))
	}
}

// Helper types for testing

type customTestHandler struct {
	name string
}

func (h *customTestHandler) Name() string        { return h.name }
func (h *customTestHandler) ContentType() string { return "application/json" }
func (h *customTestHandler) FormatEvent(event *claude.Event) ([]byte, error) {
	return json.Marshal(event)
}
func (h *customTestHandler) FormatComplete(events []*claude.Event) ([]byte, error) {
	return json.Marshal(events)
}
