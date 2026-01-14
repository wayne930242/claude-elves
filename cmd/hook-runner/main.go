package main

import (
	"context"
	"fmt"
	"os"

	"github.com/anthropics/claude-elves/internal/hooks"
)

// This is an example hook runner that demonstrates how to use the hooks framework.
// You can customize this by:
// 1. Adding your own handlers
// 2. Using built-in handlers with custom configuration
// 3. Creating entirely custom handlers
//
// Usage:
//   HOOK_INPUT='{"event":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}}' ./hook-runner
//
// Or configure in .claude/settings.json:
//   {
//     "hooks": {
//       "PreToolUse": [{
//         "matcher": "Bash",
//         "hooks": [{
//           "type": "command",
//           "command": "/path/to/hook-runner"
//         }]
//       }]
//     }
//   }

func main() {
	// Create a new runner
	runner := hooks.NewRunner()

	// ==========================================================================
	// Register your custom handlers here
	// ==========================================================================

	// Option 1: Use built-in handlers
	runner.Register(hooks.SessionStart, hooks.BuiltinHandlers.LogSessionStart)
	runner.Register(hooks.PreToolUse, hooks.BuiltinHandlers.BlockDangerousBash)
	runner.Register(hooks.PostToolUse, hooks.BuiltinHandlers.LogToolExecution)

	// Option 2: Use built-in handlers with custom configuration
	runner.Register(hooks.SessionStart, hooks.BuiltinHandlers.InjectContext(
		"This is a custom context injected at session start.",
	))

	// Option 3: Restrict tools to a whitelist
	// runner.Register(hooks.PreToolUse, hooks.BuiltinHandlers.AllowOnlyTools(
	// 	[]string{"Read", "Grep", "Glob", "Bash"},
	// ))

	// Option 4: Block specific tools
	// runner.Register(hooks.PreToolUse, hooks.BuiltinHandlers.BlockTools(
	// 	[]string{"WebFetch", "WebSearch"},
	// ))

	// Option 5: Auto-approve certain permission requests
	// runner.Register(hooks.PermissionRequest, hooks.BuiltinHandlers.AutoApprove(
	// 	[]string{"Read", "Grep", "Glob"},
	// ))

	// Option 6: Create your own custom handler
	runner.Register(hooks.PreToolUse, customBashValidator)

	// ==========================================================================
	// Run the hook
	// ==========================================================================

	ctx := context.Background()
	if err := runner.RunCLI(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Hook runner error: %v\n", err)
		os.Exit(1)
	}
}

// customBashValidator is an example of a completely custom handler
func customBashValidator(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
	if input.ToolName != "Bash" {
		return &hooks.HookOutput{Continue: true}, nil
	}

	command, _ := input.ToolInput["command"].(string)

	// Example: Block commands that access sensitive directories
	sensitivePatterns := []string{
		"/etc/passwd",
		"/etc/shadow",
		"~/.ssh",
		"~/.aws",
		".env",
	}

	for _, pattern := range sensitivePatterns {
		if containsString(command, pattern) {
			return &hooks.HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: fmt.Sprintf("Access to sensitive path blocked: %s", pattern),
			}, nil
		}
	}

	return &hooks.HookOutput{Continue: true}, nil
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
