package elves

import (
	"context"
	"regexp"
	"strings"

	"github.com/anthropics/claude-elves/internal/hooks"
)

// BuiltinHooks provides pre-built hook handlers for common use cases
var BuiltinHooks = struct {
	// BlockDangerousBash blocks dangerous bash commands
	BlockDangerousBash hooks.HookCallback

	// AllowOnlyTools returns a hook that only allows specified tools
	AllowOnlyTools func(allowed []string) hooks.HookCallback

	// BlockTools returns a hook that blocks specified tools
	BlockTools func(blocked []string) hooks.HookCallback

	// InjectContext returns a hook that injects system context
	InjectContext func(context string) hooks.HookCallback

	// AutoApprove returns a hook that auto-approves specified permissions
	AutoApprove func(patterns []string) hooks.HookCallback

	// LogAllTools logs all tool usage
	LogAllTools hooks.HookCallback
}{
	BlockDangerousBash: blockDangerousBash,
	AllowOnlyTools:     allowOnlyTools,
	BlockTools:         blockTools,
	InjectContext:      injectContext,
	AutoApprove:        autoApprove,
	LogAllTools:        logAllTools,
}

// Dangerous command patterns
var dangerousPatterns = []string{
	`rm\s+(-rf?|--recursive)`,
	`rm\s+.*\s+/`,
	`dd\s+`,
	`mkfs`,
	`:(){ :|:& };:`, // Fork bomb
	`>\s*/dev/sd`,
	`chmod\s+777`,
	`curl.*\|\s*(ba)?sh`,
	`wget.*\|\s*(ba)?sh`,
}

func blockDangerousBash(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
	if input.ToolName != "Bash" {
		return &hooks.HookOutput{Continue: true}, nil
	}

	command, ok := input.ToolInput["command"].(string)
	if !ok {
		return &hooks.HookOutput{Continue: true}, nil
	}

	for _, pattern := range dangerousPatterns {
		if matched, _ := regexp.MatchString(pattern, command); matched {
			return &hooks.HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: "Dangerous command blocked: " + pattern,
			}, nil
		}
	}

	return &hooks.HookOutput{Continue: true}, nil
}

func allowOnlyTools(allowed []string) hooks.HookCallback {
	allowedMap := make(map[string]bool)
	for _, tool := range allowed {
		allowedMap[tool] = true
	}

	return func(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
		if !allowedMap[input.ToolName] {
			return &hooks.HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: "Tool not in allowed list: " + input.ToolName,
			}, nil
		}
		return &hooks.HookOutput{Continue: true}, nil
	}
}

func blockTools(blocked []string) hooks.HookCallback {
	blockedMap := make(map[string]bool)
	for _, tool := range blocked {
		blockedMap[tool] = true
	}

	return func(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
		if blockedMap[input.ToolName] {
			return &hooks.HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: "Tool is blocked: " + input.ToolName,
			}, nil
		}
		return &hooks.HookOutput{Continue: true}, nil
	}
}

func injectContext(systemContext string) hooks.HookCallback {
	return func(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
		return &hooks.HookOutput{
			Continue:      true,
			SystemMessage: systemContext,
		}, nil
	}
}

func autoApprove(patterns []string) hooks.HookCallback {
	return func(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
		for _, pattern := range patterns {
			if matched, _ := regexp.MatchString(pattern, input.ToolName); matched {
				return &hooks.HookOutput{
					Continue:           true,
					PermissionDecision: "allow",
				}, nil
			}
		}
		return &hooks.HookOutput{Continue: true}, nil
	}
}

func logAllTools(ctx context.Context, input *hooks.HookInput) (*hooks.HookOutput, error) {
	// Log tool usage (could be extended to write to file/external service)
	return &hooks.HookOutput{
		Continue:          true,
		AdditionalContext: strings.Join([]string{"Tool:", input.ToolName}, " "),
	}, nil
}
