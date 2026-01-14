package hooks

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// HookEvent represents the type of hook event
type HookEvent string

const (
	// PreToolUse runs before a tool is executed
	PreToolUse HookEvent = "PreToolUse"
	// PostToolUse runs after a tool completes
	PostToolUse HookEvent = "PostToolUse"
	// PermissionRequest runs when permission is requested
	PermissionRequest HookEvent = "PermissionRequest"
	// UserPromptSubmit runs when user submits a prompt
	UserPromptSubmit HookEvent = "UserPromptSubmit"
	// Notification runs when a notification is sent
	Notification HookEvent = "Notification"
	// Stop runs when Claude stops responding
	Stop HookEvent = "Stop"
	// SubagentStop runs when a subagent stops
	SubagentStop HookEvent = "SubagentStop"
	// PreCompact runs before context compaction
	PreCompact HookEvent = "PreCompact"
	// SessionStart runs when a session starts
	SessionStart HookEvent = "SessionStart"
	// SessionEnd runs when a session ends
	SessionEnd HookEvent = "SessionEnd"
)

// HookType represents the type of hook execution
type HookType string

const (
	CommandHook HookType = "command"
	PromptHook  HookType = "prompt"
)

// Hook represents a single hook configuration
type Hook struct {
	Type    HookType          `json:"type"`
	Command string            `json:"command,omitempty"`
	Prompt  string            `json:"prompt,omitempty"`
	Timeout int               `json:"timeout,omitempty"` // seconds, default 60
	Env     map[string]string `json:"env,omitempty"`
}

// HookMatcher represents a hook matcher configuration
type HookMatcher struct {
	Matcher string `json:"matcher,omitempty"` // regex pattern or empty
	Hooks   []Hook `json:"hooks"`
}

// HooksConfig represents the complete hooks configuration
type HooksConfig struct {
	Hooks map[HookEvent][]HookMatcher `json:"hooks"`
}

// HookInput is the input passed to hook commands
type HookInput struct {
	Event       HookEvent              `json:"event"`
	SessionID   string                 `json:"session_id,omitempty"`
	ToolName    string                 `json:"tool_name,omitempty"`
	ToolInput   map[string]interface{} `json:"tool_input,omitempty"`
	ToolOutput  interface{}            `json:"tool_output,omitempty"`
	Prompt      string                 `json:"prompt,omitempty"`
	ProjectDir  string                 `json:"project_dir,omitempty"`
	Environment map[string]string      `json:"environment,omitempty"`
}

// HookOutput is the expected output from hook commands
type HookOutput struct {
	Continue           bool                   `json:"continue"`
	StopReason         string                 `json:"stopReason,omitempty"`
	SuppressOutput     bool                   `json:"suppressOutput,omitempty"`
	SystemMessage      string                 `json:"systemMessage,omitempty"`
	Decision           string                 `json:"decision,omitempty"` // "block" or empty
	PermissionDecision string                 `json:"permissionDecision,omitempty"` // "allow", "deny", "ask"
	UpdatedInput       map[string]interface{} `json:"updatedInput,omitempty"`
	AdditionalContext  string                 `json:"additionalContext,omitempty"`
}

// Manager handles hook execution
type Manager struct {
	config     *HooksConfig
	projectDir string
	mu         sync.RWMutex
	callbacks  map[HookEvent][]HookCallback
}

// HookCallback is a function-based hook
type HookCallback func(ctx context.Context, input *HookInput) (*HookOutput, error)

// NewManager creates a new hook manager
func NewManager(projectDir string) *Manager {
	return &Manager{
		config:     &HooksConfig{Hooks: make(map[HookEvent][]HookMatcher)},
		projectDir: projectDir,
		callbacks:  make(map[HookEvent][]HookCallback),
	}
}

// LoadConfig loads hooks configuration from a JSON file
func (m *Manager) LoadConfig(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No config file is OK
		}
		return fmt.Errorf("failed to read hooks config: %w", err)
	}

	var config HooksConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse hooks config: %w", err)
	}

	m.config = &config
	return nil
}

// RegisterCallback registers a programmatic hook callback
func (m *Manager) RegisterCallback(event HookEvent, callback HookCallback) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.callbacks[event] = append(m.callbacks[event], callback)
}

// Execute runs all matching hooks for an event
func (m *Manager) Execute(ctx context.Context, event HookEvent, input *HookInput) ([]*HookOutput, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	input.Event = event
	input.ProjectDir = m.projectDir

	var outputs []*HookOutput
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	// Execute config-based hooks
	matchers := m.config.Hooks[event]
	for _, matcher := range matchers {
		if !m.matches(matcher.Matcher, input.ToolName) {
			continue
		}

		for _, hook := range matcher.Hooks {
			wg.Add(1)
			go func(h Hook) {
				defer wg.Done()

				output, err := m.executeHook(ctx, h, input)
				mu.Lock()
				defer mu.Unlock()

				if err != nil && firstErr == nil {
					firstErr = err
				}
				if output != nil {
					outputs = append(outputs, output)
				}
			}(hook)
		}
	}

	// Execute callback-based hooks
	callbacks := m.callbacks[event]
	for _, callback := range callbacks {
		wg.Add(1)
		go func(cb HookCallback) {
			defer wg.Done()

			output, err := cb(ctx, input)
			mu.Lock()
			defer mu.Unlock()

			if err != nil && firstErr == nil {
				firstErr = err
			}
			if output != nil {
				outputs = append(outputs, output)
			}
		}(callback)
	}

	wg.Wait()
	return outputs, firstErr
}

// matches checks if a tool name matches the matcher pattern
func (m *Manager) matches(pattern, toolName string) bool {
	if pattern == "" || pattern == "*" {
		return true
	}

	// Try as regex
	re, err := regexp.Compile(pattern)
	if err != nil {
		// Fall back to exact match
		return pattern == toolName
	}

	return re.MatchString(toolName)
}

// executeHook executes a single hook
func (m *Manager) executeHook(ctx context.Context, hook Hook, input *HookInput) (*HookOutput, error) {
	timeout := 60 * time.Second
	if hook.Timeout > 0 {
		timeout = time.Duration(hook.Timeout) * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	switch hook.Type {
	case CommandHook:
		return m.executeCommand(ctx, hook.Command, hook.Env, input)
	case PromptHook:
		// Prompt hooks are handled by Claude, return as system message
		return &HookOutput{
			Continue:      true,
			SystemMessage: hook.Prompt,
		}, nil
	default:
		return nil, fmt.Errorf("unknown hook type: %s", hook.Type)
	}
}

// executeCommand runs a command hook
func (m *Manager) executeCommand(ctx context.Context, command string, hookEnv map[string]string, input *HookInput) (*HookOutput, error) {
	// Expand environment variables in command
	command = os.Expand(command, func(key string) string {
		switch key {
		case "CLAUDE_PROJECT_DIR":
			return m.projectDir
		default:
			return os.Getenv(key)
		}
	})

	// Prepare input JSON
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal hook input: %w", err)
	}

	// Execute command
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = m.projectDir
	cmd.Stdin = nil

	// Set environment
	env := append(os.Environ(),
		fmt.Sprintf("CLAUDE_PROJECT_DIR=%s", m.projectDir),
		fmt.Sprintf("HOOK_INPUT=%s", string(inputJSON)),
	)

	// Add hook-specific environment variables
	for k, v := range hookEnv {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	cmd.Env = env

	output, err := cmd.Output()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
			if exitCode == 2 {
				// Blocking error
				return &HookOutput{
					Continue:   false,
					StopReason: string(exitErr.Stderr),
				}, nil
			}
		} else {
			return nil, fmt.Errorf("hook command failed: %w", err)
		}
	}

	// Parse output as JSON if possible
	var hookOutput HookOutput
	if len(output) > 0 {
		if err := json.Unmarshal(output, &hookOutput); err != nil {
			// Not JSON, treat as text output
			log.Debug().Str("output", string(output)).Msg("Hook output (non-JSON)")
			hookOutput.Continue = true
		}
	} else {
		hookOutput.Continue = true
	}

	return &hookOutput, nil
}

// GenerateClaudeHooksConfig generates a Claude Code compatible hooks config
func (m *Manager) GenerateClaudeHooksConfig(outputPath string) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Create directory if needed
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create hooks config directory: %w", err)
	}

	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal hooks config: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write hooks config: %w", err)
	}

	return nil
}

// SetHook adds or updates a hook configuration
func (m *Manager) SetHook(event HookEvent, matcher string, hook Hook) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Find existing matcher
	for i, existing := range m.config.Hooks[event] {
		if existing.Matcher == matcher {
			m.config.Hooks[event][i].Hooks = append(m.config.Hooks[event][i].Hooks, hook)
			return
		}
	}

	// Add new matcher
	m.config.Hooks[event] = append(m.config.Hooks[event], HookMatcher{
		Matcher: matcher,
		Hooks:   []Hook{hook},
	})
}
