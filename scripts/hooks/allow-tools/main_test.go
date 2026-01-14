package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestAllowTools(t *testing.T) {
	// Build the binary first
	cmd := exec.Command("go", "build", "-o", "allow-tools-test", ".")
	cmd.Dir = "."
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build: %v", err)
	}
	defer os.Remove("allow-tools-test")

	tests := []struct {
		name         string
		toolName     string
		allowedTools string
		shouldAllow  bool
	}{
		{"default allowed Read", "Read", "", true},
		{"default allowed Write", "Write", "", true},
		{"default allowed Glob", "Glob", "", true},
		{"default blocked Bash", "Bash", "", false},
		{"custom allowed", "Bash", "Bash,Read", true},
		{"custom blocked", "Write", "Read,Glob", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := HookInput{
				Event:    "PreToolUse",
				ToolName: tt.toolName,
			}
			inputJSON, _ := json.Marshal(input)

			cmd := exec.Command("./allow-tools-test")
			env := append(os.Environ(), "HOOK_INPUT="+string(inputJSON))
			if tt.allowedTools != "" {
				env = append(env, "ALLOWED_TOOLS="+tt.allowedTools)
			}
			cmd.Env = env

			output, err := cmd.Output()
			if err != nil {
				t.Fatalf("Command failed: %v", err)
			}

			var result HookOutput
			if err := json.Unmarshal(output, &result); err != nil {
				t.Fatalf("Failed to parse output: %v", err)
			}

			if tt.shouldAllow && !result.Continue {
				t.Errorf("expected tool to be allowed, got: %s", result.StopReason)
			}
			if !tt.shouldAllow && result.Continue {
				t.Errorf("expected tool to be blocked")
			}
		})
	}
}
