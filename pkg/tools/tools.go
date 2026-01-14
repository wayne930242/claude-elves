// Package tools provides public interfaces for creating custom MCP tools.
//
// MCP tools extend Claude's capabilities with custom functionality.
//
// Example:
//
//	tool := &tools.Tool{
//	    Name:        "my_tool",
//	    Description: "My custom tool",
//	    InputSchema: tools.Schema{
//	        "type": "object",
//	        "properties": tools.Schema{
//	            "input": tools.Schema{"type": "string"},
//	        },
//	    },
//	    Handler: func(ctx context.Context, input tools.Input) (*tools.Result, error) {
//	        return tools.Text("Hello!"), nil
//	    },
//	}
//
//	server := elves.New(
//	    elves.WithTool(tool),
//	)
package tools

import (
	"context"
	"encoding/json"

	"github.com/anthropics/claude-elves/internal/mcp/tools"
)

// Re-export types from internal for public use
type (
	// Tool represents an MCP tool definition
	Tool = tools.Tool

	// Handler is the function signature for tool implementations
	Handler = tools.ToolHandler

	// Result represents the result of a tool execution
	Result = tools.ToolResult
)

// Schema is a convenience type for JSON schema definitions
type Schema = map[string]interface{}

// Input is a convenience type for tool input
type Input = map[string]interface{}

// Text creates a text result
func Text(text string) *Result {
	return tools.NewTextResult(text)
}

// JSON creates a JSON result
func JSON(data interface{}) (*Result, error) {
	return tools.NewJSONResult(data)
}

// Error creates an error result
func Error(err error) *Result {
	return tools.NewErrorResult(err)
}

// Builder provides a fluent API for creating tools
type Builder struct {
	tool *Tool
}

// NewTool creates a new tool builder
func NewTool(name string) *Builder {
	return &Builder{
		tool: &Tool{
			Name: name,
		},
	}
}

// Description sets the tool description
func (b *Builder) Description(desc string) *Builder {
	b.tool.Description = desc
	return b
}

// Schema sets the input schema
func (b *Builder) Schema(schema Schema) *Builder {
	b.tool.InputSchema = schema
	return b
}

// StringParam adds a string parameter to the schema
func (b *Builder) StringParam(name, description string, required bool) *Builder {
	b.ensureSchema()
	props := b.tool.InputSchema["properties"].(Schema)
	props[name] = Schema{
		"type":        "string",
		"description": description,
	}
	if required {
		b.addRequired(name)
	}
	return b
}

// IntParam adds an integer parameter to the schema
func (b *Builder) IntParam(name, description string, required bool) *Builder {
	b.ensureSchema()
	props := b.tool.InputSchema["properties"].(Schema)
	props[name] = Schema{
		"type":        "integer",
		"description": description,
	}
	if required {
		b.addRequired(name)
	}
	return b
}

// BoolParam adds a boolean parameter to the schema
func (b *Builder) BoolParam(name, description string, required bool) *Builder {
	b.ensureSchema()
	props := b.tool.InputSchema["properties"].(Schema)
	props[name] = Schema{
		"type":        "boolean",
		"description": description,
	}
	if required {
		b.addRequired(name)
	}
	return b
}

// Handler sets the tool handler function
func (b *Builder) Handler(fn func(ctx context.Context, input Input) (*Result, error)) *Builder {
	b.tool.Handler = fn
	return b
}

// Build returns the configured tool
func (b *Builder) Build() *Tool {
	return b.tool
}

func (b *Builder) ensureSchema() {
	if b.tool.InputSchema == nil {
		b.tool.InputSchema = Schema{
			"type":       "object",
			"properties": Schema{},
		}
	}
	if _, ok := b.tool.InputSchema["properties"]; !ok {
		b.tool.InputSchema["properties"] = Schema{}
	}
}

func (b *Builder) addRequired(name string) {
	if b.tool.InputSchema["required"] == nil {
		b.tool.InputSchema["required"] = []string{}
	}
	req := b.tool.InputSchema["required"].([]string)
	b.tool.InputSchema["required"] = append(req, name)
}

// GetString extracts a string from input
func GetString(input Input, key string) string {
	if v, ok := input[key].(string); ok {
		return v
	}
	return ""
}

// GetInt extracts an integer from input
func GetInt(input Input, key string) int {
	switch v := input[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	case json.Number:
		i, _ := v.Int64()
		return int(i)
	}
	return 0
}

// GetBool extracts a boolean from input
func GetBool(input Input, key string) bool {
	if v, ok := input[key].(bool); ok {
		return v
	}
	return false
}

// GetMap extracts a map from input
func GetMap(input Input, key string) Input {
	if v, ok := input[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

// GetSlice extracts a slice from input
func GetSlice(input Input, key string) []interface{} {
	if v, ok := input[key].([]interface{}); ok {
		return v
	}
	return nil
}
