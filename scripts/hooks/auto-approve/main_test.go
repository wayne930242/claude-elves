package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"testing"
)

func TestAutoApprove(t *testing.T) {
	// Build the binary first
	cmd := exec.Command("go", "build", "-o", "auto-approve-test", ".")
	cmd.Dir = "."
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build: %v", err)
	}
	defer os.Remove("auto-approve-test")

	tests := []struct {
		name           string
		event          string
		toolName       string
		patterns       string
		shouldApprove  bool
	}{
		{"non-permission event", "PreToolUse", "Read", "Read", false},
		{"no patterns", "PermissionRequest", "Read", "", false},
		{"exact match", "PermissionRequest", "Read", "Read,Write", true},
		{"regex match", "PermissionRequest", "ReadFile", "Read.*", true},
		{"no match", "PermissionRequest", "Bash", "Read,Write", false},
		{"multiple patterns", "PermissionRequest", "Glob", "Read,Write,Glob", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := HookInput{
				Event:    tt.event,
				ToolName: tt.toolName,
			}
			inputJSON, _ := json.Marshal(input)

			cmd := exec.Command("./auto-approve-test")
			env := append(os.Environ(), "HOOK_INPUT="+string(inputJSON))
			if tt.patterns != "" {
				env = append(env, "AUTO_APPROVE_PATTERNS="+tt.patterns)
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

			if tt.shouldApprove && result.PermissionDecision != "allow" {
				t.Errorf("expected permission to be approved")
			}
			if !tt.shouldApprove && result.PermissionDecision == "allow" {
				t.Errorf("expected permission not to be auto-approved")
			}
		})
	}
}
