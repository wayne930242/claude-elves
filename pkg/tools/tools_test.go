package tools

import (
	"context"
	"errors"
	"testing"
)

func TestText(t *testing.T) {
	result := Text("hello world")
	if result == nil {
		t.Fatal("Text() returned nil")
	}
	if len(result.Content) != 1 {
		t.Errorf("expected 1 content block, got %d", len(result.Content))
	}
	if result.Content[0].Type != "text" {
		t.Errorf("expected type 'text', got '%s'", result.Content[0].Type)
	}
	if result.Content[0].Text != "hello world" {
		t.Errorf("expected text 'hello world', got '%s'", result.Content[0].Text)
	}
	if result.IsError {
		t.Error("expected IsError to be false")
	}
}

func TestJSON(t *testing.T) {
	data := map[string]string{"key": "value"}
	result, err := JSON(data)
	if err != nil {
		t.Fatalf("JSON() returned error: %v", err)
	}
	if result == nil {
		t.Fatal("JSON() returned nil")
	}
	if len(result.Content) != 1 {
		t.Errorf("expected 1 content block, got %d", len(result.Content))
	}
	if result.Content[0].Type != "text" {
		t.Errorf("expected type 'text', got '%s'", result.Content[0].Type)
	}
}

func TestError(t *testing.T) {
	err := errors.New("test error")
	result := Error(err)
	if result == nil {
		t.Fatal("Error() returned nil")
	}
	if !result.IsError {
		t.Error("expected IsError to be true")
	}
	if result.Content[0].Text != "test error" {
		t.Errorf("expected text 'test error', got '%s'", result.Content[0].Text)
	}
}

func TestNewTool(t *testing.T) {
	builder := NewTool("test_tool")
	if builder == nil {
		t.Fatal("NewTool() returned nil")
	}
	if builder.tool.Name != "test_tool" {
		t.Errorf("expected name 'test_tool', got '%s'", builder.tool.Name)
	}
}

func TestBuilderDescription(t *testing.T) {
	tool := NewTool("test").
		Description("Test description").
		Build()

	if tool.Description != "Test description" {
		t.Errorf("expected description 'Test description', got '%s'", tool.Description)
	}
}

func TestBuilderStringParam(t *testing.T) {
	tool := NewTool("test").
		StringParam("input", "Input value", true).
		Build()

	props, ok := tool.InputSchema["properties"].(Schema)
	if !ok {
		t.Fatal("properties not found in schema")
	}

	param, ok := props["input"].(Schema)
	if !ok {
		t.Fatal("input param not found")
	}

	if param["type"] != "string" {
		t.Errorf("expected type 'string', got '%v'", param["type"])
	}

	if param["description"] != "Input value" {
		t.Errorf("expected description 'Input value', got '%v'", param["description"])
	}

	required, ok := tool.InputSchema["required"].([]string)
	if !ok {
		t.Fatal("required not found in schema")
	}
	if len(required) != 1 || required[0] != "input" {
		t.Errorf("expected required ['input'], got %v", required)
	}
}

func TestBuilderIntParam(t *testing.T) {
	tool := NewTool("test").
		IntParam("count", "Count value", false).
		Build()

	props := tool.InputSchema["properties"].(Schema)
	param := props["count"].(Schema)

	if param["type"] != "integer" {
		t.Errorf("expected type 'integer', got '%v'", param["type"])
	}
}

func TestBuilderBoolParam(t *testing.T) {
	tool := NewTool("test").
		BoolParam("enabled", "Enable flag", false).
		Build()

	props := tool.InputSchema["properties"].(Schema)
	param := props["enabled"].(Schema)

	if param["type"] != "boolean" {
		t.Errorf("expected type 'boolean', got '%v'", param["type"])
	}
}

func TestBuilderHandler(t *testing.T) {
	handlerCalled := false
	tool := NewTool("test").
		Handler(func(ctx context.Context, input Input) (*Result, error) {
			handlerCalled = true
			return Text("result"), nil
		}).
		Build()

	if tool.Handler == nil {
		t.Fatal("handler not set")
	}

	_, err := tool.Handler(context.Background(), Input{})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if !handlerCalled {
		t.Error("handler was not called")
	}
}

func TestGetString(t *testing.T) {
	input := Input{"key": "value", "other": 123}

	if v := GetString(input, "key"); v != "value" {
		t.Errorf("expected 'value', got '%s'", v)
	}
	if v := GetString(input, "other"); v != "" {
		t.Errorf("expected empty string for non-string, got '%s'", v)
	}
	if v := GetString(input, "missing"); v != "" {
		t.Errorf("expected empty string for missing key, got '%s'", v)
	}
}

func TestGetInt(t *testing.T) {
	input := Input{
		"int":     42,
		"float":   3.14,
		"string":  "not int",
		"missing": nil,
	}

	if v := GetInt(input, "int"); v != 42 {
		t.Errorf("expected 42, got %d", v)
	}
	if v := GetInt(input, "float"); v != 3 {
		t.Errorf("expected 3 (truncated float), got %d", v)
	}
	if v := GetInt(input, "string"); v != 0 {
		t.Errorf("expected 0 for non-int, got %d", v)
	}
	if v := GetInt(input, "missing"); v != 0 {
		t.Errorf("expected 0 for missing key, got %d", v)
	}
}

func TestGetBool(t *testing.T) {
	input := Input{"true": true, "false": false, "string": "not bool"}

	if v := GetBool(input, "true"); v != true {
		t.Error("expected true")
	}
	if v := GetBool(input, "false"); v != false {
		t.Error("expected false")
	}
	if v := GetBool(input, "string"); v != false {
		t.Error("expected false for non-bool")
	}
	if v := GetBool(input, "missing"); v != false {
		t.Error("expected false for missing key")
	}
}

func TestGetMap(t *testing.T) {
	inner := map[string]interface{}{"nested": "value"}
	input := Input{"map": inner, "string": "not map"}

	result := GetMap(input, "map")
	if result == nil {
		t.Fatal("expected map, got nil")
	}
	if result["nested"] != "value" {
		t.Errorf("expected nested value 'value', got '%v'", result["nested"])
	}

	if result := GetMap(input, "string"); result != nil {
		t.Error("expected nil for non-map")
	}
	if result := GetMap(input, "missing"); result != nil {
		t.Error("expected nil for missing key")
	}
}

func TestGetSlice(t *testing.T) {
	slice := []interface{}{"a", "b", "c"}
	input := Input{"slice": slice, "string": "not slice"}

	result := GetSlice(input, "slice")
	if result == nil {
		t.Fatal("expected slice, got nil")
	}
	if len(result) != 3 {
		t.Errorf("expected length 3, got %d", len(result))
	}

	if result := GetSlice(input, "string"); result != nil {
		t.Error("expected nil for non-slice")
	}
}

func TestCompleteToolBuild(t *testing.T) {
	tool := NewTool("weather").
		Description("Get weather for a city").
		StringParam("city", "City name", true).
		BoolParam("metric", "Use metric units", false).
		Handler(func(ctx context.Context, input Input) (*Result, error) {
			city := GetString(input, "city")
			return Text("Weather in " + city + ": Sunny"), nil
		}).
		Build()

	if tool.Name != "weather" {
		t.Errorf("expected name 'weather', got '%s'", tool.Name)
	}
	if tool.Description != "Get weather for a city" {
		t.Errorf("unexpected description: %s", tool.Description)
	}
	if tool.Handler == nil {
		t.Error("handler should not be nil")
	}

	// Test execution
	result, err := tool.Handler(context.Background(), Input{"city": "Tokyo"})
	if err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if result.Content[0].Text != "Weather in Tokyo: Sunny" {
		t.Errorf("unexpected result: %s", result.Content[0].Text)
	}
}
