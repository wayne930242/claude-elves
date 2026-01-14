package response

import (
	"testing"
	"time"
)

func TestNewBaseHandler(t *testing.T) {
	handler := NewBaseHandler("test", "application/json")

	if handler.Name() != "test" {
		t.Errorf("expected name 'test', got '%s'", handler.Name())
	}
	if handler.ContentType() != "application/json" {
		t.Errorf("expected content type 'application/json', got '%s'", handler.ContentType())
	}
}

func TestExtractContent(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello "},
		{Type: EventTool, ToolName: "Read"},
		{Type: EventAssistant, Content: "World"},
		{Type: EventEnd},
	}

	content := ExtractContent(events)
	if content != "Hello World" {
		t.Errorf("expected 'Hello World', got '%s'", content)
	}
}

func TestExtractContentEmpty(t *testing.T) {
	events := []*Event{
		{Type: EventTool, ToolName: "Read"},
		{Type: EventEnd},
	}

	content := ExtractContent(events)
	if content != "" {
		t.Errorf("expected empty string, got '%s'", content)
	}
}

func TestExtractTools(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
		{Type: EventTool, ToolName: "Read"},
		{Type: EventTool, ToolName: "Write"},
		{Type: EventAssistant, Content: "World"},
		{Type: EventTool, ToolName: "Bash"},
	}

	tools := ExtractTools(events)
	if len(tools) != 3 {
		t.Fatalf("expected 3 tools, got %d", len(tools))
	}
	if tools[0] != "Read" || tools[1] != "Write" || tools[2] != "Bash" {
		t.Errorf("unexpected tools: %v", tools)
	}
}

func TestExtractToolsEmpty(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
	}

	tools := ExtractTools(events)
	if len(tools) != 0 {
		t.Errorf("expected empty tools, got %v", tools)
	}
}

func TestExtractSessionID(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
		{Type: EventTool, SessionID: "session-123"},
		{Type: EventEnd},
	}

	sessionID := ExtractSessionID(events)
	if sessionID != "session-123" {
		t.Errorf("expected 'session-123', got '%s'", sessionID)
	}
}

func TestExtractSessionIDFirst(t *testing.T) {
	events := []*Event{
		{Type: EventInit, SessionID: "first-session"},
		{Type: EventTool, SessionID: "second-session"},
	}

	sessionID := ExtractSessionID(events)
	if sessionID != "first-session" {
		t.Errorf("expected 'first-session' (first found), got '%s'", sessionID)
	}
}

func TestExtractSessionIDEmpty(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
	}

	sessionID := ExtractSessionID(events)
	if sessionID != "" {
		t.Errorf("expected empty session ID, got '%s'", sessionID)
	}
}

func TestExtractErrors(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
		{Type: EventError, Error: "Error 1"},
		{Type: EventTool, ToolName: "Read"},
		{Type: EventError, Error: "Error 2"},
	}

	errors := ExtractErrors(events)
	if len(errors) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(errors))
	}
	if errors[0] != "Error 1" || errors[1] != "Error 2" {
		t.Errorf("unexpected errors: %v", errors)
	}
}

func TestExtractErrorsEmpty(t *testing.T) {
	events := []*Event{
		{Type: EventAssistant, Content: "Hello"},
		{Type: EventEnd},
	}

	errors := ExtractErrors(events)
	if len(errors) != 0 {
		t.Errorf("expected no errors, got %v", errors)
	}
}

func TestExtractErrorsEmptyString(t *testing.T) {
	events := []*Event{
		{Type: EventError, Error: ""},  // Empty error should be ignored
		{Type: EventError, Error: "Real error"},
	}

	errors := ExtractErrors(events)
	if len(errors) != 1 {
		t.Fatalf("expected 1 error (empty should be ignored), got %d", len(errors))
	}
	if errors[0] != "Real error" {
		t.Errorf("expected 'Real error', got '%s'", errors[0])
	}
}

func TestEventTypeConstants(t *testing.T) {
	// Verify event type constants are correctly re-exported
	if EventAssistant != "assistant" {
		t.Errorf("EventAssistant mismatch")
	}
	if EventTool != "tool" {
		t.Errorf("EventTool mismatch")
	}
	if EventToolResult != "tool_result" {
		t.Errorf("EventToolResult mismatch")
	}
	if EventThinking != "thinking" {
		t.Errorf("EventThinking mismatch")
	}
	if EventError != "error" {
		t.Errorf("EventError mismatch")
	}
	if EventEnd != "end" {
		t.Errorf("EventEnd mismatch")
	}
	if EventInit != "init" {
		t.Errorf("EventInit mismatch")
	}
	if EventSystemMsg != "system" {
		t.Errorf("EventSystemMsg mismatch")
	}
}

func TestComplexEventExtraction(t *testing.T) {
	now := time.Now()
	events := []*Event{
		{Type: EventInit, SessionID: "sess-1", Timestamp: now},
		{Type: EventAssistant, Content: "I will read the file.", Timestamp: now},
		{Type: EventTool, ToolName: "Read", ToolInput: map[string]interface{}{"path": "/test.txt"}, Timestamp: now},
		{Type: EventToolResult, ToolName: "Read", ToolOutput: "file content", Timestamp: now},
		{Type: EventAssistant, Content: " The file contains: test.", Timestamp: now},
		{Type: EventEnd, SessionID: "sess-1", Metadata: map[string]interface{}{"cost_usd": 0.01}, Timestamp: now},
	}

	content := ExtractContent(events)
	if content != "I will read the file. The file contains: test." {
		t.Errorf("unexpected content: %s", content)
	}

	tools := ExtractTools(events)
	if len(tools) != 1 || tools[0] != "Read" {
		t.Errorf("unexpected tools: %v", tools)
	}

	sessionID := ExtractSessionID(events)
	if sessionID != "sess-1" {
		t.Errorf("unexpected session ID: %s", sessionID)
	}

	errors := ExtractErrors(events)
	if len(errors) != 0 {
		t.Errorf("unexpected errors: %v", errors)
	}
}
