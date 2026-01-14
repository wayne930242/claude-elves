package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all configuration for the service
type Config struct {
	// Server settings
	Port        string
	Environment string

	// Claude Code settings
	ClaudeBin        string
	ClaudeWorkspace  string
	ClaudeConfigPath string
	ClaudeModel      string

	// Authentication mode: "oauth" or "api_key"
	AuthMode      string
	AnthropicKey  string // Used when AuthMode is "api_key"

	// Hook configuration paths
	HooksConfigPath string

	// MCP configuration
	MCPConfigPath   string
	MCPToolsEnabled []string

	// Response handler
	ResponseHandler string // "default", "slack", "discord", "linear", "custom"

	// Timeouts
	ClaudeTimeout     time.Duration
	SSEHeartbeat      time.Duration
	ShutdownTimeout   time.Duration

	// Feature flags
	EnableSSE        bool
	EnableWebhook    bool
	EnableMCP        bool
	DangerousMode    bool // Skip permission checks
}

// Load creates a Config from environment variables
func Load() *Config {
	return &Config{
		// Server
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),

		// Claude Code
		ClaudeBin:        getEnv("CLAUDE_BIN", "claude"),
		ClaudeWorkspace:  getEnv("CLAUDE_WORKSPACE", "/workspace"),
		ClaudeConfigPath: getEnv("CLAUDE_CONFIG_PATH", ""),
		ClaudeModel:      getEnv("CLAUDE_MODEL", ""),

		// Authentication
		AuthMode:     getEnv("AUTH_MODE", "oauth"), // "oauth" or "api_key"
		AnthropicKey: getEnv("ANTHROPIC_API_KEY", ""),

		// Hooks
		HooksConfigPath: getEnv("HOOKS_CONFIG_PATH", ""),

		// MCP
		MCPConfigPath:   getEnv("MCP_CONFIG_PATH", ""),
		MCPToolsEnabled: getEnvList("MCP_TOOLS_ENABLED", []string{}),

		// Response handler
		ResponseHandler: getEnv("RESPONSE_HANDLER", "default"),

		// Timeouts
		ClaudeTimeout:   getDuration("CLAUDE_TIMEOUT", 10*time.Minute),
		SSEHeartbeat:    getDuration("SSE_HEARTBEAT", 30*time.Second),
		ShutdownTimeout: getDuration("SHUTDOWN_TIMEOUT", 30*time.Second),

		// Features
		EnableSSE:     getBool("ENABLE_SSE", true),
		EnableWebhook: getBool("ENABLE_WEBHOOK", true),
		EnableMCP:     getBool("ENABLE_MCP", true),
		DangerousMode: getBool("DANGEROUS_MODE", false),
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.AuthMode == "api_key" && c.AnthropicKey == "" {
		return ErrMissingAPIKey
	}
	return nil
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// Helper functions

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvList(key string, defaultValue []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.Split(value, ",")
}

func getBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return b
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return defaultValue
	}
	return d
}

// Errors
type ConfigError string

func (e ConfigError) Error() string { return string(e) }

const (
	ErrMissingAPIKey ConfigError = "ANTHROPIC_API_KEY is required when AUTH_MODE is 'api_key'"
)
