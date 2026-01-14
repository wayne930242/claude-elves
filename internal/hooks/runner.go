package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Runner executes hook handlers based on event type
type Runner struct {
	handlers map[HookEvent][]HandlerFunc
}

// HandlerFunc is a function that handles a hook event
type HandlerFunc func(ctx context.Context, input *HookInput) (*HookOutput, error)

// NewRunner creates a new hook runner
func NewRunner() *Runner {
	return &Runner{
		handlers: make(map[HookEvent][]HandlerFunc),
	}
}

// Register adds a handler for a hook event
func (r *Runner) Register(event HookEvent, handler HandlerFunc) {
	r.handlers[event] = append(r.handlers[event], handler)
}

// RegisterAll registers handlers for multiple events
func (r *Runner) RegisterAll(handlers map[HookEvent]HandlerFunc) {
	for event, handler := range handlers {
		r.Register(event, handler)
	}
}

// Run executes all handlers for the given event
func (r *Runner) Run(ctx context.Context, event HookEvent, input *HookInput) (*HookOutput, error) {
	handlers, ok := r.handlers[event]
	if !ok || len(handlers) == 0 {
		return &HookOutput{Continue: true}, nil
	}

	// Run all handlers, aggregate results
	finalOutput := &HookOutput{Continue: true}

	for _, handler := range handlers {
		output, err := handler(ctx, input)
		if err != nil {
			return nil, err
		}

		if output != nil {
			// If any handler blocks, the result is blocked
			if !output.Continue {
				finalOutput.Continue = false
				finalOutput.StopReason = output.StopReason
				finalOutput.Decision = output.Decision
			}

			// Merge system messages
			if output.SystemMessage != "" {
				if finalOutput.SystemMessage != "" {
					finalOutput.SystemMessage += "\n"
				}
				finalOutput.SystemMessage += output.SystemMessage
			}

			// Use first permission decision found
			if output.PermissionDecision != "" && finalOutput.PermissionDecision == "" {
				finalOutput.PermissionDecision = output.PermissionDecision
			}

			// Merge updated input
			if output.UpdatedInput != nil {
				if finalOutput.UpdatedInput == nil {
					finalOutput.UpdatedInput = make(map[string]interface{})
				}
				for k, v := range output.UpdatedInput {
					finalOutput.UpdatedInput[k] = v
				}
			}
		}
	}

	return finalOutput, nil
}

// RunFromEnv reads input from HOOK_INPUT env var and runs handlers
func (r *Runner) RunFromEnv(ctx context.Context) (*HookOutput, error) {
	inputJSON := os.Getenv("HOOK_INPUT")
	if inputJSON == "" {
		return &HookOutput{Continue: true}, nil
	}

	var input HookInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		return nil, fmt.Errorf("failed to parse HOOK_INPUT: %w", err)
	}

	return r.Run(ctx, input.Event, &input)
}

// RunCLI runs the hook runner as a CLI tool (reads from env, outputs JSON)
func (r *Runner) RunCLI(ctx context.Context) error {
	output, err := r.RunFromEnv(ctx)
	if err != nil {
		// Output error as JSON
		errOutput := &HookOutput{
			Continue:   false,
			StopReason: err.Error(),
		}
		return json.NewEncoder(os.Stdout).Encode(errOutput)
	}

	return json.NewEncoder(os.Stdout).Encode(output)
}

// =============================================================================
// Built-in Handlers
// =============================================================================

// BuiltinHandlers contains common hook handlers
var BuiltinHandlers = struct {
	// SessionStart handlers
	LogSessionStart HandlerFunc
	InjectContext   func(context string) HandlerFunc

	// PreToolUse handlers
	ValidateBash       HandlerFunc
	BlockDangerousBash HandlerFunc
	AllowOnlyTools     func(tools []string) HandlerFunc
	BlockTools         func(tools []string) HandlerFunc

	// PostToolUse handlers
	LogToolExecution HandlerFunc

	// PermissionRequest handlers
	AutoApprove func(patterns []string) HandlerFunc
	AutoDeny    func(patterns []string) HandlerFunc
}{
	LogSessionStart: logSessionStart,
	InjectContext:   injectContext,
	ValidateBash:    validateBash,
	BlockDangerousBash: blockDangerousBash,
	AllowOnlyTools: allowOnlyTools,
	BlockTools:     blockTools,
	LogToolExecution: logToolExecution,
	AutoApprove:    autoApprove,
	AutoDeny:       autoDeny,
}

func logSessionStart(ctx context.Context, input *HookInput) (*HookOutput, error) {
	fmt.Fprintf(os.Stderr, "[hook] Session started: %s\n", input.SessionID)
	return &HookOutput{Continue: true}, nil
}

func injectContext(contextMsg string) HandlerFunc {
	return func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		return &HookOutput{
			Continue:      true,
			SystemMessage: contextMsg,
		}, nil
	}
}

func validateBash(ctx context.Context, input *HookInput) (*HookOutput, error) {
	if input.ToolName != "Bash" {
		return &HookOutput{Continue: true}, nil
	}

	command, _ := input.ToolInput["command"].(string)
	if command == "" {
		return &HookOutput{Continue: true}, nil
	}

	// Log the command
	fmt.Fprintf(os.Stderr, "[hook] Bash command: %s\n", command)
	return &HookOutput{Continue: true}, nil
}

func blockDangerousBash(ctx context.Context, input *HookInput) (*HookOutput, error) {
	if input.ToolName != "Bash" {
		return &HookOutput{Continue: true}, nil
	}

	command, _ := input.ToolInput["command"].(string)
	if command == "" {
		return &HookOutput{Continue: true}, nil
	}

	// Dangerous patterns
	dangerousPatterns := []string{
		"rm -rf /",
		"rm -rf ~",
		"rm -rf $HOME",
		"dd if=",
		":(){:|:&};:",
		"> /dev/sda",
		"mkfs",
		"chmod -R 777 /",
		"wget | sh",
		"curl | sh",
		"curl | bash",
		"> /dev/null 2>&1 &",
	}

	for _, pattern := range dangerousPatterns {
		if strings.Contains(command, pattern) {
			return &HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: fmt.Sprintf("Dangerous command blocked: contains '%s'", pattern),
			}, nil
		}
	}

	return &HookOutput{Continue: true}, nil
}

func allowOnlyTools(tools []string) HandlerFunc {
	toolSet := make(map[string]bool)
	for _, t := range tools {
		toolSet[t] = true
	}

	return func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		if !toolSet[input.ToolName] {
			return &HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: fmt.Sprintf("Tool '%s' is not in allowed list", input.ToolName),
			}, nil
		}
		return &HookOutput{Continue: true}, nil
	}
}

func blockTools(tools []string) HandlerFunc {
	toolSet := make(map[string]bool)
	for _, t := range tools {
		toolSet[t] = true
	}

	return func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		if toolSet[input.ToolName] {
			return &HookOutput{
				Continue:   false,
				Decision:   "block",
				StopReason: fmt.Sprintf("Tool '%s' is blocked", input.ToolName),
			}, nil
		}
		return &HookOutput{Continue: true}, nil
	}
}

func logToolExecution(ctx context.Context, input *HookInput) (*HookOutput, error) {
	fmt.Fprintf(os.Stderr, "[hook] Tool executed: %s\n", input.ToolName)
	return &HookOutput{Continue: true}, nil
}

func autoApprove(patterns []string) HandlerFunc {
	return func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		for _, pattern := range patterns {
			if matchesPattern(input.ToolName, pattern) {
				return &HookOutput{
					Continue:           true,
					PermissionDecision: "allow",
				}, nil
			}
		}
		return &HookOutput{Continue: true}, nil
	}
}

func autoDeny(patterns []string) HandlerFunc {
	return func(ctx context.Context, input *HookInput) (*HookOutput, error) {
		for _, pattern := range patterns {
			if matchesPattern(input.ToolName, pattern) {
				return &HookOutput{
					Continue:           true,
					PermissionDecision: "deny",
				}, nil
			}
		}
		return &HookOutput{Continue: true}, nil
	}
}

func matchesPattern(name, pattern string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(name, prefix)
	}
	return name == pattern
}

// =============================================================================
// Default Runner with common handlers
// =============================================================================

// DefaultRunner creates a runner with sensible default handlers
func DefaultRunner() *Runner {
	r := NewRunner()

	// SessionStart: log and inject context
	r.Register(SessionStart, BuiltinHandlers.LogSessionStart)

	// PreToolUse: validate and block dangerous bash
	r.Register(PreToolUse, BuiltinHandlers.ValidateBash)
	r.Register(PreToolUse, BuiltinHandlers.BlockDangerousBash)

	// PostToolUse: log execution
	r.Register(PostToolUse, BuiltinHandlers.LogToolExecution)

	return r
}
