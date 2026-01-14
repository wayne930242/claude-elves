package hooks

import (
	"context"
	"testing"
)

func TestNewOutput(t *testing.T) {
	output := NewOutput()
	if !output.Continue {
		t.Error("expected Continue to be true")
	}
}

func TestBlock(t *testing.T) {
	output := Block("test reason")
	if output.Continue {
		t.Error("expected Continue to be false")
	}
	if output.Decision != "block" {
		t.Errorf("expected Decision 'block', got '%s'", output.Decision)
	}
	if output.StopReason != "test reason" {
		t.Errorf("expected StopReason 'test reason', got '%s'", output.StopReason)
	}
}

func TestAllow(t *testing.T) {
	output := Allow()
	if !output.Continue {
		t.Error("expected Continue to be true")
	}
}

func TestAllowWithContext(t *testing.T) {
	output := AllowWithContext("additional info")
	if !output.Continue {
		t.Error("expected Continue to be true")
	}
	if output.AdditionalContext != "additional info" {
		t.Errorf("expected AdditionalContext 'additional info', got '%s'", output.AdditionalContext)
	}
}

func TestInjectSystem(t *testing.T) {
	output := InjectSystem("system message")
	if !output.Continue {
		t.Error("expected Continue to be true")
	}
	if output.SystemMessage != "system message" {
		t.Errorf("expected SystemMessage 'system message', got '%s'", output.SystemMessage)
	}
}

func TestBuilder(t *testing.T) {
	called := false
	callback := NewBuilder(PreToolUse).
		ForTools("Bash", "Write").
		Do(func(ctx context.Context, input *Input) (*Output, error) {
			called = true
			return Allow(), nil
		}).
		Build()

	// Test matching tool
	input := &Input{ToolName: "Bash"}
	output, err := callback(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("callback should have been called for matching tool")
	}
	if !output.Continue {
		t.Error("expected Continue to be true")
	}

	// Test non-matching tool
	called = false
	input = &Input{ToolName: "Read"}
	output, err = callback(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called {
		t.Error("callback should not have been called for non-matching tool")
	}
}

func TestBuilderNoMatchers(t *testing.T) {
	called := false
	callback := NewBuilder(PreToolUse).
		Do(func(ctx context.Context, input *Input) (*Output, error) {
			called = true
			return Allow(), nil
		}).
		Build()

	input := &Input{ToolName: "AnyTool"}
	_, err := callback(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("callback should have been called when no matchers specified")
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		pattern string
		value   string
		match   bool
	}{
		{"*", "anything", true},
		{"", "anything", true},
		{"Bash", "Bash", true},
		{"Bash", "Read", false},
		{"Read*", "Read", true},
		{"Read*", "ReadFile", true},
		{"Read*", "Write", false},
	}

	for _, tt := range tests {
		result := matchPattern(tt.pattern, tt.value)
		if result != tt.match {
			t.Errorf("matchPattern(%q, %q) = %v, want %v", tt.pattern, tt.value, result, tt.match)
		}
	}
}

func TestEventConstants(t *testing.T) {
	// Verify that our constants match the internal ones
	if PreToolUse != "PreToolUse" {
		t.Errorf("PreToolUse mismatch")
	}
	if PostToolUse != "PostToolUse" {
		t.Errorf("PostToolUse mismatch")
	}
	if SessionStart != "SessionStart" {
		t.Errorf("SessionStart mismatch")
	}
	if SessionEnd != "SessionEnd" {
		t.Errorf("SessionEnd mismatch")
	}
}
