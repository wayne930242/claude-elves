package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/claude-elves/internal/config"
	"github.com/anthropics/claude-elves/internal/hooks"
	"github.com/rs/zerolog/log"
)

// Executor manages Claude Code process execution
type Executor struct {
	config      *config.Config
	hooks       *hooks.Manager
	subscribers map[string][]chan *Event
	mu          sync.RWMutex
}

// NewExecutor creates a new Claude executor
func NewExecutor(cfg *config.Config, hooksMgr *hooks.Manager) *Executor {
	return &Executor{
		config:      cfg,
		hooks:       hooksMgr,
		subscribers: make(map[string][]chan *Event),
	}
}

// Subscribe creates a new event channel for a conversation
func (e *Executor) Subscribe(conversationID string) chan *Event {
	e.mu.Lock()
	defer e.mu.Unlock()

	ch := make(chan *Event, 100)
	e.subscribers[conversationID] = append(e.subscribers[conversationID], ch)
	return ch
}

// Unsubscribe removes an event channel
func (e *Executor) Unsubscribe(conversationID string, ch chan *Event) {
	e.mu.Lock()
	defer e.mu.Unlock()

	subs := e.subscribers[conversationID]
	for i, sub := range subs {
		if sub == ch {
			e.subscribers[conversationID] = append(subs[:i], subs[i+1:]...)
			close(ch)
			break
		}
	}

	if len(e.subscribers[conversationID]) == 0 {
		delete(e.subscribers, conversationID)
	}
}

// broadcast sends an event to all subscribers
func (e *Executor) broadcast(conversationID string, event *Event) {
	e.mu.RLock()
	subs := e.subscribers[conversationID]
	e.mu.RUnlock()

	for _, ch := range subs {
		select {
		case ch <- event:
		default:
			log.Warn().Str("conversation_id", conversationID).Msg("Subscriber channel full, dropping event")
		}
	}
}

// Execute runs Claude Code with the given options
func (e *Executor) Execute(ctx context.Context, conversationID string, opts ExecuteOptions) (string, error) {
	// Execute SessionStart hook
	if e.hooks != nil {
		input := &hooks.HookInput{
			SessionID: opts.SessionID,
			Prompt:    opts.Prompt,
		}
		outputs, err := e.hooks.Execute(ctx, hooks.SessionStart, input)
		if err != nil {
			log.Warn().Err(err).Msg("SessionStart hook failed")
		}
		for _, output := range outputs {
			if !output.Continue {
				return "", fmt.Errorf("session blocked by hook: %s", output.StopReason)
			}
			if output.SystemMessage != "" {
				opts.SystemPrompt = opts.SystemPrompt + "\n" + output.SystemMessage
			}
		}
	}

	args := e.buildArgs(opts)
	cmd := exec.CommandContext(ctx, e.config.ClaudeBin, args...)
	cmd.Dir = e.config.ClaudeWorkspace
	cmd.Env = e.buildEnv(opts)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start claude: %w", err)
	}

	log.Info().
		Str("conversation_id", conversationID).
		Strs("args", args).
		Msg("Started Claude process")

	e.broadcast(conversationID, &Event{
		Type:      EventInit,
		Timestamp: time.Now(),
		Metadata:  map[string]interface{}{"status": "started"},
	})

	var sessionID string
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		sessionID = e.processOutput(ctx, conversationID, stdout, opts)
	}()

	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			log.Debug().Str("stderr", scanner.Text()).Msg("Claude stderr")
		}
	}()

	wg.Wait()
	err = cmd.Wait()

	if e.hooks != nil {
		input := &hooks.HookInput{SessionID: sessionID}
		e.hooks.Execute(ctx, hooks.SessionEnd, input)
	}

	e.broadcast(conversationID, &Event{
		Type:      EventEnd,
		SessionID: sessionID,
		Timestamp: time.Now(),
	})

	if err != nil {
		return sessionID, fmt.Errorf("claude process failed: %w", err)
	}

	return sessionID, nil
}

// buildArgs constructs command line arguments
func (e *Executor) buildArgs(opts ExecuteOptions) []string {
	args := []string{
		"-p", opts.Prompt,
		"--output-format", "stream-json",
	}

	if opts.SessionID != "" {
		args = append(args, "--resume", opts.SessionID)
	} else if opts.Continue {
		args = append(args, "--continue")
	}

	if e.config.ClaudeModel != "" {
		args = append(args, "--model", e.config.ClaudeModel)
	}

	if e.config.DangerousMode {
		args = append(args, "--dangerously-skip-permissions")
	}

	if opts.MCPConfig != "" {
		args = append(args, "--mcp-config", opts.MCPConfig)
	} else if e.config.MCPConfigPath != "" {
		args = append(args, "--mcp-config", e.config.MCPConfigPath)
	}

	if len(opts.AllowedTools) > 0 {
		args = append(args, "--allowedTools", strings.Join(opts.AllowedTools, ","))
	}

	if opts.SystemPrompt != "" {
		args = append(args, "--append-system-prompt", opts.SystemPrompt)
	}

	return args
}

// buildEnv constructs environment variables
func (e *Executor) buildEnv(opts ExecuteOptions) []string {
	env := os.Environ()

	if e.config.ClaudeConfigPath != "" {
		env = append(env, fmt.Sprintf("CLAUDE_CONFIG_DIR=%s", e.config.ClaudeConfigPath))
	}

	if e.config.AuthMode == "api_key" && e.config.AnthropicKey != "" {
		env = append(env, fmt.Sprintf("ANTHROPIC_API_KEY=%s", e.config.AnthropicKey))
	}

	for k, v := range opts.Environment {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	return env
}

// processOutput handles the stream-json output
func (e *Executor) processOutput(ctx context.Context, conversationID string, reader io.Reader, opts ExecuteOptions) string {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	var sessionID string
	var currentContent strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var msg map[string]interface{}
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			log.Debug().Str("line", line).Msg("Non-JSON line from Claude")
			continue
		}

		event := parseStreamMessage(msg, &currentContent)
		if event == nil {
			continue
		}

		if event.SessionID != "" {
			sessionID = event.SessionID
		}

		// Execute hooks for tool events
		if e.hooks != nil {
			switch event.Type {
			case EventTool:
				input := &hooks.HookInput{
					SessionID: sessionID,
					ToolName:  event.ToolName,
					ToolInput: event.ToolInput,
				}
				outputs, _ := e.hooks.Execute(ctx, hooks.PreToolUse, input)
				for _, output := range outputs {
					if output.Decision == "block" {
						event.Type = EventError
						event.Error = "Tool blocked by hook"
					}
				}

			case EventToolResult:
				input := &hooks.HookInput{
					SessionID:  sessionID,
					ToolName:   event.ToolName,
					ToolOutput: event.ToolOutput,
				}
				e.hooks.Execute(ctx, hooks.PostToolUse, input)
			}
		}

		e.broadcast(conversationID, event)
	}

	return sessionID
}
