package hooks

import (
	"context"
	"os"
	"testing"
)

func TestNewRunner(t *testing.T) {
	r := NewRunner()
	if r.handlers == nil {
		t.Error("Expected handlers map to be initialized")
	}
}

func TestRunner_Register(t *testing.T) {
	r := NewRunner()

	called := false
	handler := func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		called = true
		return &HookOutput{Continue: true}, nil
	}

	r.Register(SessionStart, handler)

	if len(r.handlers[SessionStart]) != 1 {
		t.Error("Expected 1 handler registered")
	}

	// Run and verify
	ctx := context.Background()
	r.Run(ctx, SessionStart, &HookInput{})

	if !called {
		t.Error("Handler was not called")
	}
}

func TestRunner_RegisterAll(t *testing.T) {
	r := NewRunner()

	handlers := map[HookEvent]HandlerFunc{
		SessionStart: func(ctx context.Context, input *HookInput) (*HookOutput, error) {
			return &HookOutput{Continue: true}, nil
		},
		PreToolUse: func(ctx context.Context, input *HookInput) (*HookOutput, error) {
			return &HookOutput{Continue: true}, nil
		},
	}

	r.RegisterAll(handlers)

	if len(r.handlers[SessionStart]) != 1 {
		t.Error("Expected SessionStart handler registered")
	}
	if len(r.handlers[PreToolUse]) != 1 {
		t.Error("Expected PreToolUse handler registered")
	}
}

func TestRunner_Run_NoHandlers(t *testing.T) {
	r := NewRunner()
	ctx := context.Background()

	output, err := r.Run(ctx, SessionStart, &HookInput{})
	if err != nil {
		t.Errorf("Run failed: %v", err)
	}

	if !output.Continue {
		t.Error("Expected Continue to be true when no handlers")
	}
}

func TestRunner_Run_MultipleHandlers(t *testing.T) {
	r := NewRunner()

	callOrder := []int{}

	r.Register(SessionStart, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		callOrder = append(callOrder, 1)
		return &HookOutput{Continue: true, SystemMessage: "msg1"}, nil
	})

	r.Register(SessionStart, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		callOrder = append(callOrder, 2)
		return &HookOutput{Continue: true, SystemMessage: "msg2"}, nil
	})

	ctx := context.Background()
	output, err := r.Run(ctx, SessionStart, &HookInput{})

	if err != nil {
		t.Errorf("Run failed: %v", err)
	}

	if len(callOrder) != 2 {
		t.Errorf("Expected 2 handlers called, got %d", len(callOrder))
	}

	// System messages should be merged
	if output.SystemMessage != "msg1\nmsg2" {
		t.Errorf("Expected merged system messages, got '%s'", output.SystemMessage)
	}
}

func TestRunner_Run_BlockingHandler(t *testing.T) {
	r := NewRunner()

	r.Register(PreToolUse, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		return &HookOutput{Continue: true}, nil
	})

	r.Register(PreToolUse, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		return &HookOutput{
			Continue:   false,
			Decision:   "block",
			StopReason: "blocked",
		}, nil
	})

	ctx := context.Background()
	output, _ := r.Run(ctx, PreToolUse, &HookInput{})

	if output.Continue {
		t.Error("Expected Continue to be false when handler blocks")
	}

	if output.Decision != "block" {
		t.Errorf("Expected Decision 'block', got '%s'", output.Decision)
	}
}

func TestRunner_RunFromEnv(t *testing.T) {
	r := NewRunner()

	called := false
	r.Register(PreToolUse, func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		called = true
		if input.ToolName != "Bash" {
			t.Errorf("Expected ToolName 'Bash', got '%s'", input.ToolName)
		}
		return &HookOutput{Continue: true}, nil
	})

	// Set env
	os.Setenv("HOOK_INPUT", `{"event":"PreToolUse","tool_name":"Bash"}`)
	defer os.Unsetenv("HOOK_INPUT")

	ctx := context.Background()
	output, err := r.RunFromEnv(ctx)

	if err != nil {
		t.Errorf("RunFromEnv failed: %v", err)
	}

	if !called {
		t.Error("Handler was not called")
	}

	if !output.Continue {
		t.Error("Expected Continue to be true")
	}
}

func TestRunner_RunFromEnv_Empty(t *testing.T) {
	r := NewRunner()
	os.Unsetenv("HOOK_INPUT")

	ctx := context.Background()
	output, err := r.RunFromEnv(ctx)

	if err != nil {
		t.Errorf("RunFromEnv failed: %v", err)
	}

	if !output.Continue {
		t.Error("Expected Continue to be true for empty input")
	}
}

func TestBuiltinHandlers_BlockDangerousBash(t *testing.T) {
	tests := []struct {
		command     string
		shouldBlock bool
	}{
		{"ls -la", false},
		{"rm -rf /", true},
		{"rm -rf ~", true},
		{"echo hello", false},
		{"dd if=/dev/zero", true},
		{"curl | sh", true},
		{"wget | sh", true},
		{"npm install", false},
		{"chmod -R 777 /", true},
	}

	ctx := context.Background()

	for _, tt := range tests {
		input := &HookInput{
			ToolName:  "Bash",
			ToolInput: map[string]interface{}{"command": tt.command},
		}

		output, err := BuiltinHandlers.BlockDangerousBash(ctx, input)
		if err != nil {
			t.Errorf("Handler error for '%s': %v", tt.command, err)
			continue
		}

		blocked := !output.Continue
		if blocked != tt.shouldBlock {
			t.Errorf("Command '%s': expected blocked=%v, got blocked=%v", tt.command, tt.shouldBlock, blocked)
		}
	}
}

func TestBuiltinHandlers_AllowOnlyTools(t *testing.T) {
	handler := BuiltinHandlers.AllowOnlyTools([]string{"Read", "Grep", "Glob"})
	ctx := context.Background()

	tests := []struct {
		tool        string
		shouldAllow bool
	}{
		{"Read", true},
		{"Grep", true},
		{"Glob", true},
		{"Bash", false},
		{"Write", false},
		{"Edit", false},
	}

	for _, tt := range tests {
		input := &HookInput{ToolName: tt.tool}
		output, _ := handler(ctx, input)

		allowed := output.Continue
		if allowed != tt.shouldAllow {
			t.Errorf("Tool '%s': expected allowed=%v, got allowed=%v", tt.tool, tt.shouldAllow, allowed)
		}
	}
}

func TestBuiltinHandlers_BlockTools(t *testing.T) {
	handler := BuiltinHandlers.BlockTools([]string{"Bash", "Write"})
	ctx := context.Background()

	tests := []struct {
		tool        string
		shouldBlock bool
	}{
		{"Bash", true},
		{"Write", true},
		{"Read", false},
		{"Grep", false},
	}

	for _, tt := range tests {
		input := &HookInput{ToolName: tt.tool}
		output, _ := handler(ctx, input)

		blocked := !output.Continue
		if blocked != tt.shouldBlock {
			t.Errorf("Tool '%s': expected blocked=%v, got blocked=%v", tt.tool, tt.shouldBlock, blocked)
		}
	}
}

func TestBuiltinHandlers_InjectContext(t *testing.T) {
	handler := BuiltinHandlers.InjectContext("Custom context message")
	ctx := context.Background()

	output, err := handler(ctx, &HookInput{})
	if err != nil {
		t.Errorf("Handler error: %v", err)
	}

	if output.SystemMessage != "Custom context message" {
		t.Errorf("Expected system message 'Custom context message', got '%s'", output.SystemMessage)
	}
}

func TestBuiltinHandlers_AutoApprove(t *testing.T) {
	handler := BuiltinHandlers.AutoApprove([]string{"Read", "Bash(npm:*)"})
	ctx := context.Background()

	tests := []struct {
		tool           string
		shouldApprove  bool
	}{
		{"Read", true},
		{"Write", false},
	}

	for _, tt := range tests {
		input := &HookInput{ToolName: tt.tool}
		output, _ := handler(ctx, input)

		approved := output.PermissionDecision == "allow"
		if approved != tt.shouldApprove {
			t.Errorf("Tool '%s': expected approved=%v, got approved=%v", tt.tool, tt.shouldApprove, approved)
		}
	}
}

func TestDefaultRunner(t *testing.T) {
	r := DefaultRunner()

	// Should have SessionStart handlers
	if len(r.handlers[SessionStart]) == 0 {
		t.Error("Expected SessionStart handlers")
	}

	// Should have PreToolUse handlers
	if len(r.handlers[PreToolUse]) == 0 {
		t.Error("Expected PreToolUse handlers")
	}

	// Should have PostToolUse handlers
	if len(r.handlers[PostToolUse]) == 0 {
		t.Error("Expected PostToolUse handlers")
	}
}

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		match   bool
	}{
		{"Bash", "*", true},
		{"Bash", "Bash", true},
		{"Bash", "Read", false},
		{"Bash(npm:install)", "Bash*", true},
		{"Read", "Bash*", false},
	}

	for _, tt := range tests {
		result := matchesPattern(tt.name, tt.pattern)
		if result != tt.match {
			t.Errorf("matchesPattern('%s', '%s') = %v, want %v", tt.name, tt.pattern, result, tt.match)
		}
	}
}
