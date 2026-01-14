package elves

import (
	"context"
	"testing"

	"github.com/anthropics/claude-elves/internal/hooks"
)

func TestNew(t *testing.T) {
	server := New()

	if server == nil {
		t.Fatal("New() returned nil")
	}

	if server.config == nil {
		t.Error("config should not be nil")
	}

	if server.responseReg == nil {
		t.Error("responseReg should not be nil")
	}

	if server.toolsReg == nil {
		t.Error("toolsReg should not be nil")
	}
}

func TestWithWorkspace(t *testing.T) {
	server := New(
		WithWorkspace("/test/workspace"),
	)

	if server.config.ClaudeWorkspace != "/test/workspace" {
		t.Errorf("expected workspace '/test/workspace', got '%s'", server.config.ClaudeWorkspace)
	}
}

func TestWithAPIKey(t *testing.T) {
	server := New(
		WithAPIKey("test-key"),
	)

	if server.config.AuthMode != "api_key" {
		t.Errorf("expected AuthMode 'api_key', got '%s'", server.config.AuthMode)
	}

	if server.config.AnthropicKey != "test-key" {
		t.Errorf("expected AnthropicKey 'test-key', got '%s'", server.config.AnthropicKey)
	}
}

func TestWithOAuth(t *testing.T) {
	server := New(
		WithOAuth(),
	)

	if server.config.AuthMode != "oauth" {
		t.Errorf("expected AuthMode 'oauth', got '%s'", server.config.AuthMode)
	}
}

func TestWithModel(t *testing.T) {
	server := New(
		WithModel("claude-sonnet-4-20250514"),
	)

	if server.config.ClaudeModel != "claude-sonnet-4-20250514" {
		t.Errorf("expected model 'claude-sonnet-4-20250514', got '%s'", server.config.ClaudeModel)
	}
}

func TestWithDangerousMode(t *testing.T) {
	server := New(
		WithDangerousMode(),
	)

	if !server.config.DangerousMode {
		t.Error("expected DangerousMode to be true")
	}
}

func TestWithHook(t *testing.T) {
	callback := func(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
		return &hooks.HookOutput{Continue: true}, nil
	}

	server := New(
		WithHook(hooks.PreToolUse, callback),
	)

	if server.hooks == nil {
		t.Error("hooks manager should not be nil")
	}
}

func TestWithMCPConfig(t *testing.T) {
	server := New(
		WithMCPConfig("/path/to/mcp.json"),
	)

	if server.config.MCPConfigPath != "/path/to/mcp.json" {
		t.Errorf("expected MCPConfigPath '/path/to/mcp.json', got '%s'", server.config.MCPConfigPath)
	}
}

func TestMultipleOptions(t *testing.T) {
	server := New(
		WithWorkspace("/test"),
		WithAPIKey("key"),
		WithModel("model"),
		WithDangerousMode(),
	)

	if server.config.ClaudeWorkspace != "/test" {
		t.Error("workspace not set correctly")
	}
	if server.config.AnthropicKey != "key" {
		t.Error("api key not set correctly")
	}
	if server.config.ClaudeModel != "model" {
		t.Error("model not set correctly")
	}
	if !server.config.DangerousMode {
		t.Error("dangerous mode not set correctly")
	}
}
