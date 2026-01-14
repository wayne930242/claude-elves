package tools

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r.tools == nil {
		t.Error("Expected tools map to be initialized")
	}
}

func TestRegistry_Register(t *testing.T) {
	r := NewRegistry()

	tool := &Tool{
		Name:        "test-tool",
		Description: "A test tool",
		InputSchema: map[string]interface{}{
			"type": "object",
		},
		Handler: func(ctx context.Context, input map[string]interface{}) (*ToolResult, error) {
			return NewTextResult("ok"), nil
		},
	}

	r.Register(tool)

	registered, ok := r.Get("test-tool")
	if !ok {
		t.Error("Expected tool to be registered")
	}

	if registered.Name != "test-tool" {
		t.Errorf("Expected name 'test-tool', got '%s'", registered.Name)
	}
}

func TestRegistry_Get(t *testing.T) {
	r := NewRegistry()

	// Test not found
	_, ok := r.Get("nonexistent")
	if ok {
		t.Error("Expected Get to return false for nonexistent tool")
	}

	// Register and get
	r.Register(&Tool{Name: "exists"})
	tool, ok := r.Get("exists")
	if !ok {
		t.Error("Expected Get to return true for existing tool")
	}
	if tool.Name != "exists" {
		t.Errorf("Expected name 'exists', got '%s'", tool.Name)
	}
}

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()

	r.Register(&Tool{Name: "tool1"})
	r.Register(&Tool{Name: "tool2"})
	r.Register(&Tool{Name: "tool3"})

	tools := r.List()
	if len(tools) != 3 {
		t.Errorf("Expected 3 tools, got %d", len(tools))
	}
}

func TestRegistry_Execute(t *testing.T) {
	r := NewRegistry()

	r.Register(&Tool{
		Name: "echo",
		Handler: func(ctx context.Context, input map[string]interface{}) (*ToolResult, error) {
			msg, _ := input["message"].(string)
			return NewTextResult(msg), nil
		},
	})

	ctx := context.Background()
	result, err := r.Execute(ctx, "echo", map[string]interface{}{
		"message": "hello world",
	})

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if len(result.Content) != 1 {
		t.Errorf("Expected 1 content block, got %d", len(result.Content))
	}

	if result.Content[0].Text != "hello world" {
		t.Errorf("Expected 'hello world', got '%s'", result.Content[0].Text)
	}
}

func TestRegistry_Execute_NotFound(t *testing.T) {
	r := NewRegistry()
	ctx := context.Background()

	_, err := r.Execute(ctx, "nonexistent", nil)
	if err == nil {
		t.Error("Expected error for nonexistent tool")
	}
}

func TestRegistry_Execute_NoHandler(t *testing.T) {
	r := NewRegistry()
	r.Register(&Tool{Name: "no-handler"})

	ctx := context.Background()
	_, err := r.Execute(ctx, "no-handler", nil)
	if err == nil {
		t.Error("Expected error for tool without handler")
	}
}

func TestNewTextResult(t *testing.T) {
	result := NewTextResult("test message")

	if len(result.Content) != 1 {
		t.Errorf("Expected 1 content block, got %d", len(result.Content))
	}

	if result.Content[0].Type != "text" {
		t.Errorf("Expected type 'text', got '%s'", result.Content[0].Type)
	}

	if result.Content[0].Text != "test message" {
		t.Errorf("Expected 'test message', got '%s'", result.Content[0].Text)
	}

	if result.IsError {
		t.Error("Expected IsError to be false")
	}
}

func TestNewJSONResult(t *testing.T) {
	data := map[string]interface{}{
		"name":  "test",
		"count": 42,
	}

	result, err := NewJSONResult(data)
	if err != nil {
		t.Errorf("NewJSONResult failed: %v", err)
	}

	if len(result.Content) != 1 {
		t.Errorf("Expected 1 content block, got %d", len(result.Content))
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	err = json.Unmarshal([]byte(result.Content[0].Text), &parsed)
	if err != nil {
		t.Errorf("Result is not valid JSON: %v", err)
	}

	if parsed["name"] != "test" {
		t.Errorf("Expected name 'test', got '%v'", parsed["name"])
	}
}

func TestNewErrorResult(t *testing.T) {
	err := errors.New("something went wrong")
	result := NewErrorResult(err)

	if !result.IsError {
		t.Error("Expected IsError to be true")
	}

	if result.Content[0].Text != "something went wrong" {
		t.Errorf("Expected error message, got '%s'", result.Content[0].Text)
	}
}

func TestTool_ToolDefinition(t *testing.T) {
	tool := &Tool{
		Name:        "my-tool",
		Description: "Does something useful",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type": "string",
				},
			},
		},
	}

	def := tool.ToolDefinition()

	if def["name"] != "my-tool" {
		t.Errorf("Expected name 'my-tool', got '%v'", def["name"])
	}

	if def["description"] != "Does something useful" {
		t.Errorf("Expected description mismatch, got '%v'", def["description"])
	}

	if def["inputSchema"] == nil {
		t.Error("Expected inputSchema to be included")
	}
}

func TestRegistry_RegisterBuiltinTools(t *testing.T) {
	r := NewRegistry()
	r.RegisterBuiltinTools()

	// Check echo tool is registered
	echo, ok := r.Get("echo")
	if !ok {
		t.Error("Expected echo tool to be registered")
	}

	if echo.Description == "" {
		t.Error("Expected echo tool to have description")
	}

	// Test echo tool works
	ctx := context.Background()
	result, err := r.Execute(ctx, "echo", map[string]interface{}{
		"message": "test",
	})

	if err != nil {
		t.Errorf("Echo tool failed: %v", err)
	}

	if result.Content[0].Text != "test" {
		t.Errorf("Expected 'test', got '%s'", result.Content[0].Text)
	}

	// Check get_env tool is registered
	_, ok = r.Get("get_env")
	if !ok {
		t.Error("Expected get_env tool to be registered")
	}
}

func TestRegistry_Concurrent(t *testing.T) {
	r := NewRegistry()

	// Register tools concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(n int) {
			r.Register(&Tool{Name: string(rune('a' + n))})
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all tools registered
	tools := r.List()
	if len(tools) != 10 {
		t.Errorf("Expected 10 tools, got %d", len(tools))
	}
}

func TestContentBlock_JSONMarshaling(t *testing.T) {
	block := ContentBlock{
		Type: "text",
		Text: "hello world",
	}

	data, err := json.Marshal(block)
	if err != nil {
		t.Errorf("Marshal failed: %v", err)
	}

	var unmarshaled ContentBlock
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Unmarshal failed: %v", err)
	}

	if unmarshaled.Type != block.Type {
		t.Error("Type mismatch")
	}

	if unmarshaled.Text != block.Text {
		t.Error("Text mismatch")
	}
}

func TestToolResult_JSONMarshaling(t *testing.T) {
	result := &ToolResult{
		Content: []ContentBlock{
			{Type: "text", Text: "result"},
		},
		IsError: false,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Marshal failed: %v", err)
	}

	var unmarshaled ToolResult
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Unmarshal failed: %v", err)
	}

	if len(unmarshaled.Content) != 1 {
		t.Error("Content length mismatch")
	}

	if unmarshaled.IsError != result.IsError {
		t.Error("IsError mismatch")
	}
}
