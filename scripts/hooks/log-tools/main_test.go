package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogTools(t *testing.T) {
	// Build the binary first
	cmd := exec.Command("go", "build", "-o", "log-tools-test", ".")
	cmd.Dir = "."
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build: %v", err)
	}
	defer os.Remove("log-tools-test")

	// Create temp log file
	tmpDir := t.TempDir()
	logFile := filepath.Join(tmpDir, "test.log")

	input := HookInput{
		Event:     "PreToolUse",
		ToolName:  "TestTool",
		SessionID: "test-session-123",
	}
	inputJSON, _ := json.Marshal(input)

	cmd = exec.Command("./log-tools-test")
	cmd.Env = append(os.Environ(),
		"HOOK_INPUT="+string(inputJSON),
		"HOOK_LOG_FILE="+logFile,
	)

	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("Command failed: %v", err)
	}

	// Check output is continue
	var result HookOutput
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("Failed to parse output: %v", err)
	}
	if !result.Continue {
		t.Error("expected Continue to be true")
	}

	// Check log file
	logContent, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	if !strings.Contains(string(logContent), "test-session-123") {
		t.Error("log should contain session ID")
	}
	if !strings.Contains(string(logContent), "TestTool") {
		t.Error("log should contain tool name")
	}
	if !strings.Contains(string(logContent), "PreToolUse") {
		t.Error("log should contain event name")
	}
}
