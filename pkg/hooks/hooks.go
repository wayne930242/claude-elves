// Package hooks provides public interfaces for creating custom hooks.
//
// Hooks allow you to intercept and modify Claude's behavior at various points
// in the execution lifecycle.
//
// Example:
//
//	hook := func(ctx context.Context, input *hooks.Input) (*hooks.Output, error) {
//	    if input.ToolName == "Bash" {
//	        // Custom validation
//	    }
//	    return &hooks.Output{Continue: true}, nil
//	}
//
//	server := elves.New(
//	    elves.WithHook(hooks.PreToolUse, hook),
//	)
package hooks

import (
	"context"

	"github.com/anthropics/claude-elves/internal/hooks"
)

// Re-export types from internal for public use
type (
	// Event represents the type of hook event
	Event = hooks.HookEvent

	// Callback is a function that handles a hook event
	Callback = hooks.HookCallback

	// Input is the input passed to hook handlers
	Input = hooks.HookInput

	// Output is the result returned from hook handlers
	Output = hooks.HookOutput
)

// Hook events
const (
	// PreToolUse runs before a tool is executed
	PreToolUse Event = hooks.PreToolUse

	// PostToolUse runs after a tool completes
	PostToolUse Event = hooks.PostToolUse

	// PermissionRequest runs when permission is requested
	PermissionRequest Event = hooks.PermissionRequest

	// UserPromptSubmit runs when user submits a prompt
	UserPromptSubmit Event = hooks.UserPromptSubmit

	// Notification runs when a notification is sent
	Notification Event = hooks.Notification

	// Stop runs when Claude stops responding
	Stop Event = hooks.Stop

	// SubagentStop runs when a subagent stops
	SubagentStop Event = hooks.SubagentStop

	// PreCompact runs before context compaction
	PreCompact Event = hooks.PreCompact

	// SessionStart runs when a session starts
	SessionStart Event = hooks.SessionStart

	// SessionEnd runs when a session ends
	SessionEnd Event = hooks.SessionEnd
)

// NewOutput creates a new hook output with Continue=true
func NewOutput() *Output {
	return &Output{Continue: true}
}

// Block creates a blocking hook output
func Block(reason string) *Output {
	return &Output{
		Continue:   false,
		Decision:   "block",
		StopReason: reason,
	}
}

// Allow creates an allowing hook output
func Allow() *Output {
	return &Output{Continue: true}
}

// AllowWithContext creates an allowing hook output with additional context
func AllowWithContext(ctx string) *Output {
	return &Output{
		Continue:          true,
		AdditionalContext: ctx,
	}
}

// InjectSystem creates an output that injects a system message
func InjectSystem(message string) *Output {
	return &Output{
		Continue:      true,
		SystemMessage: message,
	}
}

// Builder provides a fluent API for creating hooks
type Builder struct {
	event    Event
	matchers []string
	callback Callback
}

// NewBuilder creates a new hook builder
func NewBuilder(event Event) *Builder {
	return &Builder{event: event}
}

// ForTools adds tool name matchers (regex patterns)
func (b *Builder) ForTools(patterns ...string) *Builder {
	b.matchers = append(b.matchers, patterns...)
	return b
}

// Do sets the callback function
func (b *Builder) Do(fn func(ctx context.Context, input *Input) (*Output, error)) *Builder {
	b.callback = fn
	return b
}

// Build returns the configured callback
func (b *Builder) Build() Callback {
	if len(b.matchers) == 0 {
		return b.callback
	}

	// Wrap callback to check matchers
	return func(ctx context.Context, input *Input) (*Output, error) {
		for _, pattern := range b.matchers {
			if matchPattern(pattern, input.ToolName) {
				return b.callback(ctx, input)
			}
		}
		return Allow(), nil
	}
}

func matchPattern(pattern, value string) bool {
	if pattern == "*" || pattern == "" {
		return true
	}
	// Simple prefix/suffix matching
	if pattern[len(pattern)-1] == '*' {
		return len(value) >= len(pattern)-1 && value[:len(pattern)-1] == pattern[:len(pattern)-1]
	}
	return pattern == value
}
