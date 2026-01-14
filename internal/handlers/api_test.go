package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/claude-elves/internal/claude"
	"github.com/anthropics/claude-elves/internal/config"
	"github.com/anthropics/claude-elves/internal/hooks"
	"github.com/anthropics/claude-elves/internal/response"
)

func newTestAPI() *API {
	cfg := &config.Config{
		Port:            "8080",
		Environment:     "test",
		ResponseHandler: "default",
		ClaudeWorkspace: "/tmp/test",
	}

	hooksMgr := hooks.NewManager(cfg.ClaudeWorkspace)
	responses := response.NewRegistry()
	executor := claude.NewExecutor(cfg, hooksMgr)

	return NewAPI(cfg, executor, hooksMgr, responses)
}

func TestHealth(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", result["status"])
	}
}

func TestReady(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	req := httptest.NewRequest("GET", "/ready", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["status"] != "ready" {
		t.Errorf("Expected status 'ready', got '%s'", result["status"])
	}
}

func TestListHandlers(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	req := httptest.NewRequest("GET", "/api/v1/handlers", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	handlers, ok := result["handlers"].([]interface{})
	if !ok {
		t.Error("Expected handlers array")
	}

	if len(handlers) < 1 {
		t.Error("Expected at least 1 handler")
	}

	if result["default"] != "default" {
		t.Errorf("Expected default handler 'default', got '%v'", result["default"])
	}
}

func TestExecute_MissingPrompt(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	body := []byte(`{}`)
	req := httptest.NewRequest("POST", "/api/v1/execute", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["error"] != true {
		t.Error("Expected error to be true")
	}
}

func TestExecute_InvalidJSON(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	body := []byte(`{invalid json}`)
	req := httptest.NewRequest("POST", "/api/v1/execute", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestExecuteStream_MissingPrompt(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	body := []byte(`{}`)
	req := httptest.NewRequest("POST", "/api/v1/execute/stream", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()

	data := map[string]string{"key": "value"}
	JSON(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["key"] != "value" {
		t.Errorf("Expected key 'value', got '%s'", result["key"])
	}
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()

	Error(w, http.StatusBadRequest, "test error")

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var result map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &result)

	if result["error"] != true {
		t.Error("Expected error to be true")
	}

	if result["message"] != "test error" {
		t.Errorf("Expected message 'test error', got '%v'", result["message"])
	}
}

func TestExecuteRequest_JSONMarshaling(t *testing.T) {
	req := ExecuteRequest{
		Prompt:       "test prompt",
		SessionID:    "session-123",
		SystemPrompt: "system prompt",
		Handler:      "slack",
		AllowedTools: []string{"Bash", "Read"},
		Environment: map[string]string{
			"VAR": "value",
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Errorf("Marshal failed: %v", err)
	}

	var unmarshaled ExecuteRequest
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Unmarshal failed: %v", err)
	}

	if unmarshaled.Prompt != req.Prompt {
		t.Error("Prompt mismatch")
	}

	if unmarshaled.Handler != req.Handler {
		t.Error("Handler mismatch")
	}

	if len(unmarshaled.AllowedTools) != 2 {
		t.Error("AllowedTools mismatch")
	}

	if unmarshaled.Environment["VAR"] != "value" {
		t.Error("Environment mismatch")
	}
}

func TestAPI_Routes(t *testing.T) {
	api := newTestAPI()
	router := api.Routes()

	// Test that routes are registered
	routes := []struct {
		method string
		path   string
	}{
		{"GET", "/health"},
		{"GET", "/ready"},
		{"POST", "/api/v1/execute"},
		{"POST", "/api/v1/execute/stream"},
		{"GET", "/api/v1/handlers"},
	}

	for _, route := range routes {
		req := httptest.NewRequest(route.method, route.path, nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		// Should not be 404 (route exists)
		if w.Code == http.StatusNotFound {
			t.Errorf("Route %s %s should exist", route.method, route.path)
		}
	}
}

func TestNewAPI(t *testing.T) {
	cfg := &config.Config{
		Port:            "8080",
		ResponseHandler: "default",
		ClaudeWorkspace: "/tmp",
	}

	hooksMgr := hooks.NewManager("/tmp")
	responses := response.NewRegistry()
	executor := claude.NewExecutor(cfg, hooksMgr)

	api := NewAPI(cfg, executor, hooksMgr, responses)

	if api.config != cfg {
		t.Error("Config not set")
	}

	if api.executor != executor {
		t.Error("Executor not set")
	}

	if api.hooks != hooksMgr {
		t.Error("Hooks manager not set")
	}

	if api.responses != responses {
		t.Error("Responses registry not set")
	}
}
