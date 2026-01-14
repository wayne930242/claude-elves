// Package elves provides a simple API for creating Claude Code webhook services.
//
// Basic usage:
//
//	server := elves.New()
//	server.Start(":8080")
//
// With customization:
//
//	server := elves.New(
//	    elves.WithWorkspace("/path/to/workspace"),
//	    elves.WithHook(hooks.PreToolUse, myHandler),
//	    elves.WithResponseHandler(&MyHandler{}),
//	)
//	server.Start(":8080")
package elves

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/anthropics/claude-elves/internal/claude"
	"github.com/anthropics/claude-elves/internal/config"
	"github.com/anthropics/claude-elves/internal/handlers"
	"github.com/anthropics/claude-elves/internal/hooks"
	"github.com/anthropics/claude-elves/internal/mcp/tools"
	"github.com/anthropics/claude-elves/internal/response"
	"github.com/anthropics/claude-elves/internal/workspace"
	"github.com/anthropics/claude-elves/pkg/template"
	"github.com/rs/zerolog/log"
)

// Server is the main Claude Elves server
type Server struct {
	config          *config.Config
	workspace       *workspace.Workspace
	hooks           *hooks.Manager
	responseReg     *response.Registry
	toolsReg        *tools.Registry
	executor        *claude.Executor
	httpServer      *http.Server
	initialized     bool
}

// New creates a new Server with the given options
func New(opts ...Option) *Server {
	s := &Server{
		config:      config.Load(),
		responseReg: response.NewRegistry(),
		toolsReg:    tools.NewRegistry(),
	}

	// Apply options
	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Option is a function that configures a Server
type Option func(*Server)

// WithWorkspace sets the workspace directory
func WithWorkspace(path string) Option {
	return func(s *Server) {
		s.config.ClaudeWorkspace = path
	}
}

// WithAPIKey sets the Anthropic API key
func WithAPIKey(key string) Option {
	return func(s *Server) {
		s.config.AuthMode = "api_key"
		s.config.AnthropicKey = key
	}
}

// WithOAuth enables OAuth mode
func WithOAuth() Option {
	return func(s *Server) {
		s.config.AuthMode = "oauth"
	}
}

// WithModel sets the Claude model to use
func WithModel(model string) Option {
	return func(s *Server) {
		s.config.ClaudeModel = model
	}
}

// WithDangerousMode enables dangerous mode (skip permissions)
func WithDangerousMode() Option {
	return func(s *Server) {
		s.config.DangerousMode = true
	}
}

// WithHook registers a hook callback
func WithHook(event hooks.HookEvent, callback hooks.HookCallback) Option {
	return func(s *Server) {
		if s.hooks == nil {
			s.hooks = hooks.NewManager(s.config.ClaudeWorkspace)
		}
		s.hooks.RegisterCallback(event, callback)
	}
}

// WithResponseHandler registers a response handler
func WithResponseHandler(handler response.Handler) Option {
	return func(s *Server) {
		s.responseReg.Register(handler)
	}
}

// WithTool registers an MCP tool
func WithTool(tool *tools.Tool) Option {
	return func(s *Server) {
		s.toolsReg.Register(tool)
	}
}

// WithMCPConfig sets the MCP configuration file path
func WithMCPConfig(path string) Option {
	return func(s *Server) {
		s.config.MCPConfigPath = path
	}
}

// Init initializes the server (called automatically by Start if not called)
func (s *Server) Init(ctx context.Context) error {
	if s.initialized {
		return nil
	}

	// Set default workspace if not set
	if s.config.ClaudeWorkspace == "" {
		s.config.ClaudeWorkspace = "/workspace"
	}

	// Ensure workspace exists and has default structure
	if err := s.ensureWorkspace(); err != nil {
		return fmt.Errorf("failed to ensure workspace: %w", err)
	}

	// Load workspace configuration
	s.workspace = workspace.New(s.config.ClaudeWorkspace)
	if err := s.workspace.Load(); err != nil {
		log.Warn().Err(err).Msg("Failed to load workspace configuration")
	}

	// Initialize hooks manager
	if s.hooks == nil {
		s.hooks = hooks.NewManager(s.config.ClaudeWorkspace)
	}

	// Load hooks from workspace settings
	if s.workspace.Settings != nil && len(s.workspace.Settings.Hooks) > 0 {
		for event, matchers := range s.workspace.Settings.Hooks {
			for _, matcher := range matchers {
				for _, hook := range matcher.Hooks {
					s.hooks.SetHook(hooks.HookEvent(event), matcher.Matcher, hooks.Hook{
						Type:    hooks.HookType(hook.Type),
						Command: hook.Command,
						Prompt:  hook.Prompt,
						Timeout: hook.Timeout,
						Env:     hook.Env,
					})
				}
			}
		}
	}

	// Initialize executor
	s.executor = claude.NewExecutor(s.config, s.hooks)

	// Register builtin tools
	s.toolsReg.RegisterBuiltinTools()

	s.initialized = true
	return nil
}

// ensureWorkspace creates the workspace with default structure if it doesn't exist
func (s *Server) ensureWorkspace() error {
	wsPath := s.config.ClaudeWorkspace

	// Create workspace directory
	if err := os.MkdirAll(wsPath, 0755); err != nil {
		return fmt.Errorf("failed to create workspace directory: %w", err)
	}

	// Create default CLAUDE.md if not exists
	claudeMDPath := filepath.Join(wsPath, "CLAUDE.md")
	if _, err := os.Stat(claudeMDPath); os.IsNotExist(err) {
		if err := os.WriteFile(claudeMDPath, []byte(template.DefaultClaudeMD), 0644); err != nil {
			return fmt.Errorf("failed to create CLAUDE.md: %w", err)
		}
	}

	// Create .claude directory structure
	claudeDir := filepath.Join(wsPath, ".claude")
	dirs := []string{
		claudeDir,
		filepath.Join(claudeDir, "skills"),
		filepath.Join(claudeDir, "commands"),
		filepath.Join(claudeDir, "agents"),
		filepath.Join(claudeDir, "rules"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create default settings.json if not exists
	settingsPath := filepath.Join(claudeDir, "settings.json")
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		if err := os.WriteFile(settingsPath, []byte(template.DefaultSettings), 0644); err != nil {
			return fmt.Errorf("failed to create settings.json: %w", err)
		}
	}

	return nil
}

// Start starts the HTTP server
func (s *Server) Start(addr string) error {
	ctx := context.Background()

	if err := s.Init(ctx); err != nil {
		return fmt.Errorf("failed to initialize server: %w", err)
	}

	// Create HTTP handler
	handler := handlers.NewAPI(s.config, s.executor, s.hooks, s.responseReg)

	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: handler.Routes(),
	}

	log.Info().Str("addr", addr).Msg("Starting Claude Elves server")
	return s.httpServer.ListenAndServe()
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}
	return s.httpServer.Shutdown(ctx)
}

// Executor returns the Claude executor for direct use
func (s *Server) Executor() *claude.Executor {
	return s.executor
}

// Workspace returns the loaded workspace configuration
func (s *Server) Workspace() *workspace.Workspace {
	return s.workspace
}

// Config returns the server configuration
func (s *Server) Config() *config.Config {
	return s.config
}
