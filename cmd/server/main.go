package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/anthropics/claude-elves/internal/config"
	"github.com/anthropics/claude-elves/internal/mcp"
	"github.com/anthropics/claude-elves/internal/mcp/tools"
	"github.com/anthropics/claude-elves/pkg/elves"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// Check for MCP server mode
	if len(os.Args) > 1 && os.Args[1] == "--mcp" {
		runMCPServer()
		return
	}

	// Run HTTP server
	runHTTPServer()
}

func runHTTPServer() {
	// Load configuration
	cfg := config.Load()

	// Setup logging
	setupLogging(cfg.IsDevelopment())

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatal().Err(err).Msg("Invalid configuration")
	}

	// Build server options
	opts := buildServerOptions(cfg)

	// Create server
	server := elves.New(opts...)

	// Initialize
	ctx := context.Background()
	if err := server.Init(ctx); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize server")
	}

	// Start server in goroutine
	go func() {
		log.Info().Str("port", cfg.Port).Msg("Starting Claude Elves server")
		if err := server.Start(":" + cfg.Port); err != nil {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Stop(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server shutdown error")
	}

	log.Info().Msg("Server stopped")
}

func buildServerOptions(cfg *config.Config) []elves.Option {
	var opts []elves.Option

	// Workspace
	if cfg.ClaudeWorkspace != "" {
		opts = append(opts, elves.WithWorkspace(cfg.ClaudeWorkspace))
	}

	// Auth mode
	if cfg.AuthMode == "api_key" && cfg.AnthropicKey != "" {
		opts = append(opts, elves.WithAPIKey(cfg.AnthropicKey))
	} else {
		opts = append(opts, elves.WithOAuth())
	}

	// Model
	if cfg.ClaudeModel != "" {
		opts = append(opts, elves.WithModel(cfg.ClaudeModel))
	}

	// Dangerous mode
	if cfg.DangerousMode {
		opts = append(opts, elves.WithDangerousMode())
	}

	// MCP config
	if cfg.MCPConfigPath != "" {
		opts = append(opts, elves.WithMCPConfig(cfg.MCPConfigPath))
	}

	return opts
}

func runMCPServer() {
	// Setup logging to stderr (stdout is for MCP protocol)
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()

	// Initialize tool registry
	toolRegistry := tools.NewRegistry()
	toolRegistry.RegisterBuiltinTools()

	// Create and run MCP server
	server := mcp.NewServer(toolRegistry)
	if err := server.Run(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("MCP server error")
	}
}

func setupLogging(development bool) {
	if development {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).
			With().
			Timestamp().
			Caller().
			Logger()
	} else {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
		log.Logger = zerolog.New(os.Stderr).
			With().
			Timestamp().
			Logger()
	}
}
