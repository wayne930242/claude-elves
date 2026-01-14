package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// Tool represents an MCP tool definition
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
	Handler     ToolHandler            `json:"-"`
}

// ToolHandler is the function signature for tool implementations
type ToolHandler func(ctx context.Context, input map[string]interface{}) (*ToolResult, error)

// ToolResult represents the result of a tool execution
type ToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock represents a content block in tool results
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// NewTextResult creates a text result
func NewTextResult(text string) *ToolResult {
	return &ToolResult{
		Content: []ContentBlock{{Type: "text", Text: text}},
	}
}

// NewJSONResult creates a JSON result
func NewJSONResult(data interface{}) (*ToolResult, error) {
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}
	return NewTextResult(string(jsonBytes)), nil
}

// NewErrorResult creates an error result
func NewErrorResult(err error) *ToolResult {
	return &ToolResult{
		Content: []ContentBlock{{Type: "text", Text: err.Error()}},
		IsError: true,
	}
}

// Registry holds all registered MCP tools
type Registry struct {
	tools map[string]*Tool
	mu    sync.RWMutex
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]*Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool *Tool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name] = tool
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (*Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

// List returns all registered tools
func (r *Registry) List() []*Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]*Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// Execute runs a tool with the given input
func (r *Registry) Execute(ctx context.Context, name string, input map[string]interface{}) (*ToolResult, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}

	if tool.Handler == nil {
		return nil, fmt.Errorf("tool has no handler: %s", name)
	}

	return tool.Handler(ctx, input)
}

// RegisterBuiltinTools registers all built-in tools
func (r *Registry) RegisterBuiltinTools() {
	// Echo tool for testing
	r.Register(&Tool{
		Name:        "echo",
		Description: "Echo back the input message. Useful for testing.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"message": map[string]interface{}{
					"type":        "string",
					"description": "The message to echo back",
				},
			},
			"required": []string{"message"},
		},
		Handler: func(ctx context.Context, input map[string]interface{}) (*ToolResult, error) {
			message, _ := input["message"].(string)
			return NewTextResult(message), nil
		},
	})

	// Env tool for getting environment variables
	r.Register(&Tool{
		Name:        "get_env",
		Description: "Get the value of an environment variable",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "The name of the environment variable",
				},
			},
			"required": []string{"name"},
		},
		Handler: func(ctx context.Context, input map[string]interface{}) (*ToolResult, error) {
			// Note: This would need to be implemented with actual env access
			return NewTextResult("Environment variable access disabled"), nil
		},
	})
}

// ToolDefinition returns the MCP tool definition format
func (t *Tool) ToolDefinition() map[string]interface{} {
	return map[string]interface{}{
		"name":        t.Name,
		"description": t.Description,
		"inputSchema": t.InputSchema,
	}
}
