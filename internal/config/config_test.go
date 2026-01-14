package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear relevant env vars
	os.Unsetenv("PORT")
	os.Unsetenv("ENVIRONMENT")
	os.Unsetenv("AUTH_MODE")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("Expected Port to be '8080', got '%s'", cfg.Port)
	}

	if cfg.Environment != "development" {
		t.Errorf("Expected Environment to be 'development', got '%s'", cfg.Environment)
	}

	if cfg.AuthMode != "oauth" {
		t.Errorf("Expected AuthMode to be 'oauth', got '%s'", cfg.AuthMode)
	}

	if !cfg.EnableSSE {
		t.Error("Expected EnableSSE to be true")
	}

	if !cfg.EnableWebhook {
		t.Error("Expected EnableWebhook to be true")
	}

	if cfg.ClaudeTimeout != 10*time.Minute {
		t.Errorf("Expected ClaudeTimeout to be 10m, got %v", cfg.ClaudeTimeout)
	}
}

func TestLoad_CustomValues(t *testing.T) {
	// Set custom values
	os.Setenv("PORT", "9090")
	os.Setenv("ENVIRONMENT", "production")
	os.Setenv("AUTH_MODE", "api_key")
	os.Setenv("ANTHROPIC_API_KEY", "sk-ant-test-key")
	os.Setenv("ENABLE_SSE", "false")
	os.Setenv("CLAUDE_TIMEOUT", "5m")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("ENVIRONMENT")
		os.Unsetenv("AUTH_MODE")
		os.Unsetenv("ANTHROPIC_API_KEY")
		os.Unsetenv("ENABLE_SSE")
		os.Unsetenv("CLAUDE_TIMEOUT")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("Expected Port to be '9090', got '%s'", cfg.Port)
	}

	if cfg.Environment != "production" {
		t.Errorf("Expected Environment to be 'production', got '%s'", cfg.Environment)
	}

	if cfg.AuthMode != "api_key" {
		t.Errorf("Expected AuthMode to be 'api_key', got '%s'", cfg.AuthMode)
	}

	if cfg.AnthropicKey != "sk-ant-test-key" {
		t.Errorf("Expected AnthropicKey to be set")
	}

	if cfg.EnableSSE {
		t.Error("Expected EnableSSE to be false")
	}

	if cfg.ClaudeTimeout != 5*time.Minute {
		t.Errorf("Expected ClaudeTimeout to be 5m, got %v", cfg.ClaudeTimeout)
	}
}

func TestValidate_OAuthMode(t *testing.T) {
	cfg := &Config{
		AuthMode: "oauth",
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("OAuth mode should not require API key: %v", err)
	}
}

func TestValidate_APIKeyMode_NoKey(t *testing.T) {
	cfg := &Config{
		AuthMode:     "api_key",
		AnthropicKey: "",
	}

	if err := cfg.Validate(); err != ErrMissingAPIKey {
		t.Errorf("Expected ErrMissingAPIKey, got %v", err)
	}
}

func TestValidate_APIKeyMode_WithKey(t *testing.T) {
	cfg := &Config{
		AuthMode:     "api_key",
		AnthropicKey: "sk-ant-test-key",
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("API key mode with key should be valid: %v", err)
	}
}

func TestIsDevelopment(t *testing.T) {
	tests := []struct {
		env      string
		expected bool
	}{
		{"development", true},
		{"production", false},
		{"staging", false},
		{"", false},
	}

	for _, tt := range tests {
		cfg := &Config{Environment: tt.env}
		if got := cfg.IsDevelopment(); got != tt.expected {
			t.Errorf("IsDevelopment() with env '%s' = %v, want %v", tt.env, got, tt.expected)
		}
	}
}

func TestGetEnvList(t *testing.T) {
	os.Setenv("TEST_LIST", "a,b,c")
	defer os.Unsetenv("TEST_LIST")

	result := getEnvList("TEST_LIST", []string{})
	expected := []string{"a", "b", "c"}

	if len(result) != len(expected) {
		t.Errorf("Expected %d items, got %d", len(expected), len(result))
	}

	for i, v := range expected {
		if result[i] != v {
			t.Errorf("Expected item %d to be '%s', got '%s'", i, v, result[i])
		}
	}
}

func TestGetEnvList_Empty(t *testing.T) {
	os.Unsetenv("TEST_LIST_EMPTY")

	result := getEnvList("TEST_LIST_EMPTY", []string{"default"})

	if len(result) != 1 || result[0] != "default" {
		t.Errorf("Expected default value, got %v", result)
	}
}

func TestGetBool(t *testing.T) {
	tests := []struct {
		value    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1", true},
		{"0", false},
		{"invalid", false}, // defaults to false on parse error
	}

	for _, tt := range tests {
		os.Setenv("TEST_BOOL", tt.value)
		result := getBool("TEST_BOOL", false)
		if result != tt.expected {
			t.Errorf("getBool('%s') = %v, want %v", tt.value, result, tt.expected)
		}
	}
	os.Unsetenv("TEST_BOOL")
}

func TestGetDuration(t *testing.T) {
	tests := []struct {
		value    string
		expected time.Duration
	}{
		{"5m", 5 * time.Minute},
		{"30s", 30 * time.Second},
		{"1h", time.Hour},
		{"invalid", time.Minute}, // default
	}

	for _, tt := range tests {
		os.Setenv("TEST_DURATION", tt.value)
		result := getDuration("TEST_DURATION", time.Minute)
		if result != tt.expected {
			t.Errorf("getDuration('%s') = %v, want %v", tt.value, result, tt.expected)
		}
	}
	os.Unsetenv("TEST_DURATION")
}
