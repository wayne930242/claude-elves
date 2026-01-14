package hooks

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	mgr := NewManager("/test/project")

	if mgr.projectDir != "/test/project" {
		t.Errorf("Expected projectDir to be '/test/project', got '%s'", mgr.projectDir)
	}

	if mgr.config == nil {
		t.Error("Expected config to be initialized")
	}

	if mgr.callbacks == nil {
		t.Error("Expected callbacks to be initialized")
	}
}

func TestLoadConfig(t *testing.T) {
	// Create temp config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "hooks.json")

	config := HooksConfig{
		Hooks: map[HookEvent][]HookMatcher{
			SessionStart: {
				{
					Hooks: []Hook{
						{Type: CommandHook, Command: "echo test", Timeout: 30},
					},
				},
			},
		},
	}

	data, _ := json.Marshal(config)
	os.WriteFile(configPath, data, 0644)

	mgr := NewManager(tmpDir)
	err := mgr.LoadConfig(configPath)

	if err != nil {
		t.Errorf("Failed to load config: %v", err)
	}

	if len(mgr.config.Hooks[SessionStart]) != 1 {
		t.Error("Expected 1 SessionStart hook")
	}
}

func TestLoadConfig_NotFound(t *testing.T) {
	mgr := NewManager("/test")
	err := mgr.LoadConfig("/nonexistent/path.json")

	// Should not error for missing config
	if err != nil {
		t.Errorf("Expected no error for missing config, got %v", err)
	}
}

func TestMatches(t *testing.T) {
	mgr := NewManager("/test")

	tests := []struct {
		pattern  string
		toolName string
		expected bool
	}{
		{"", "Bash", true},           // Empty matches all
		{"*", "Bash", true},          // Wildcard matches all
		{"Bash", "Bash", true},       // Exact match
		{"Bash", "Read", false},      // No match
		{"Bash|Read", "Bash", true},  // Regex OR
		{"Bash|Read", "Read", true},  // Regex OR
		{"Bash|Read", "Write", false},// Regex OR no match
		{".*Tool", "MyTool", true},   // Regex wildcard
		{"Write|Edit", "Edit", true}, // Multiple options
	}

	for _, tt := range tests {
		result := mgr.matches(tt.pattern, tt.toolName)
		if result != tt.expected {
			t.Errorf("matches('%s', '%s') = %v, want %v", tt.pattern, tt.toolName, result, tt.expected)
		}
	}
}

func TestRegisterCallback(t *testing.T) {
	mgr := NewManager("/test")

	called := false
	callback := func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		called = true
		return &HookOutput{Continue: true}, nil
	}

	mgr.RegisterCallback(SessionStart, callback)

	if len(mgr.callbacks[SessionStart]) != 1 {
		t.Error("Expected 1 callback registered")
	}

	// Execute and verify callback was called
	ctx := context.Background()
	_, err := mgr.Execute(ctx, SessionStart, &HookInput{})

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if !called {
		t.Error("Callback was not called")
	}
}

func TestExecute_MultipleCallbacks(t *testing.T) {
	mgr := NewManager("/test")

	callCount := 0
	for i := 0; i < 3; i++ {
		mgr.RegisterCallback(SessionStart, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
			callCount++
			return &HookOutput{Continue: true}, nil
		})
	}

	ctx := context.Background()
	outputs, err := mgr.Execute(ctx, SessionStart, &HookInput{})

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if len(outputs) != 3 {
		t.Errorf("Expected 3 outputs, got %d", len(outputs))
	}

	// Note: callbacks run in parallel, so we just check they all ran
	time.Sleep(10 * time.Millisecond) // Allow goroutines to complete
	if callCount != 3 {
		t.Errorf("Expected 3 callbacks to be called, got %d", callCount)
	}
}

func TestSetHook(t *testing.T) {
	mgr := NewManager("/test")

	hook := Hook{
		Type:    CommandHook,
		Command: "echo hello",
		Timeout: 30,
	}

	mgr.SetHook(PreToolUse, "Bash", hook)

	if len(mgr.config.Hooks[PreToolUse]) != 1 {
		t.Error("Expected 1 hook matcher")
	}

	if mgr.config.Hooks[PreToolUse][0].Matcher != "Bash" {
		t.Error("Expected matcher to be 'Bash'")
	}

	// Add another hook to same matcher
	hook2 := Hook{
		Type:    CommandHook,
		Command: "echo world",
	}
	mgr.SetHook(PreToolUse, "Bash", hook2)

	if len(mgr.config.Hooks[PreToolUse]) != 1 {
		t.Error("Expected still 1 hook matcher")
	}

	if len(mgr.config.Hooks[PreToolUse][0].Hooks) != 2 {
		t.Error("Expected 2 hooks in matcher")
	}
}

func TestGenerateClaudeHooksConfig(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "generated", "hooks.json")

	mgr := NewManager(tmpDir)
	mgr.SetHook(SessionStart, "", Hook{
		Type:    CommandHook,
		Command: "test-command",
	})

	err := mgr.GenerateClaudeHooksConfig(outputPath)
	if err != nil {
		t.Errorf("GenerateClaudeHooksConfig failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("Expected config file to be created")
	}

	// Verify content
	data, _ := os.ReadFile(outputPath)
	var config HooksConfig
	json.Unmarshal(data, &config)

	if len(config.Hooks[SessionStart]) != 1 {
		t.Error("Expected 1 SessionStart hook in generated config")
	}
}

func TestHookOutput_JSONMarshaling(t *testing.T) {
	output := HookOutput{
		Continue:           true,
		SystemMessage:      "test message",
		PermissionDecision: "allow",
	}

	data, err := json.Marshal(output)
	if err != nil {
		t.Errorf("Failed to marshal HookOutput: %v", err)
	}

	var unmarshaled HookOutput
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal HookOutput: %v", err)
	}

	if unmarshaled.Continue != output.Continue {
		t.Error("Continue field mismatch")
	}

	if unmarshaled.SystemMessage != output.SystemMessage {
		t.Error("SystemMessage field mismatch")
	}
}

func TestHookInput_JSONMarshaling(t *testing.T) {
	input := HookInput{
		Event:     PreToolUse,
		SessionID: "test-session",
		ToolName:  "Bash",
		ToolInput: map[string]interface{}{
			"command": "ls -la",
		},
	}

	data, err := json.Marshal(input)
	if err != nil {
		t.Errorf("Failed to marshal HookInput: %v", err)
	}

	var unmarshaled HookInput
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal HookInput: %v", err)
	}

	if unmarshaled.ToolName != input.ToolName {
		t.Error("ToolName field mismatch")
	}
}
