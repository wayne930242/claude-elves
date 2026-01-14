package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/anthropics/claude-elves/internal/claude"
	"github.com/anthropics/claude-elves/internal/config"
	"github.com/anthropics/claude-elves/internal/hooks"
	"github.com/anthropics/claude-elves/internal/response"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// API holds all dependencies for HTTP handlers
type API struct {
	config    *config.Config
	executor  *claude.Executor
	hooks     *hooks.Manager
	responses *response.Registry
}

// NewAPI creates a new API handler
func NewAPI(cfg *config.Config, exec *claude.Executor, hooksMgr *hooks.Manager, responses *response.Registry) *API {
	return &API{
		config:    cfg,
		executor:  exec,
		hooks:     hooksMgr,
		responses: responses,
	}
}

// Routes returns the API routes
func (a *API) Routes() chi.Router {
	r := chi.NewRouter()

	// Health endpoints
	r.Get("/health", a.Health)
	r.Get("/ready", a.Ready)

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		// Execute Claude - simple webhook style
		r.Post("/execute", a.Execute)
		r.Post("/execute/stream", a.ExecuteStream)

		// Response handlers
		r.Get("/handlers", a.ListHandlers)
	})

	return r
}

// Health returns service health status
func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready returns service readiness status
func (a *API) Ready(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// ExecuteRequest is the request body for /execute
type ExecuteRequest struct {
	Prompt       string            `json:"prompt"`
	SessionID    string            `json:"session_id,omitempty"`
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Handler      string            `json:"handler,omitempty"` // Response handler name
	AllowedTools []string          `json:"allowed_tools,omitempty"`
	Environment  map[string]string `json:"environment,omitempty"`
	MCPConfig    string            `json:"mcp_config,omitempty"`
}

// Execute handles synchronous Claude execution (webhook style)
func (a *API) Execute(w http.ResponseWriter, r *http.Request) {
	var req ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Prompt == "" {
		Error(w, http.StatusBadRequest, "Prompt is required")
		return
	}

	// Generate conversation ID
	conversationID := uuid.New().String()

	// Subscribe to events
	eventCh := a.executor.Subscribe(conversationID)
	defer a.executor.Unsubscribe(conversationID, eventCh)

	// Collect events
	var events []*claude.Event
	done := make(chan struct{})

	go func() {
		for event := range eventCh {
			events = append(events, event)
			if event.Type == claude.EventEnd || event.Type == claude.EventError {
				close(done)
				return
			}
		}
	}()

	// Execute Claude
	opts := claude.ExecuteOptions{
		Prompt:       req.Prompt,
		SessionID:    req.SessionID,
		SystemPrompt: req.SystemPrompt,
		AllowedTools: req.AllowedTools,
		Environment:  req.Environment,
		MCPConfig:    req.MCPConfig,
	}

	sessionID, err := a.executor.Execute(r.Context(), conversationID, opts)
	if err != nil {
		log.Error().Err(err).Msg("Claude execution failed")
	}

	// Wait for completion
	<-done

	// Get response handler
	handlerName := req.Handler
	if handlerName == "" {
		handlerName = a.config.ResponseHandler
	}
	handler := a.responses.Get(handlerName)

	// Format response
	responseData, err := handler.FormatComplete(events)
	if err != nil {
		Error(w, http.StatusInternalServerError, "Failed to format response")
		return
	}

	// Add session ID header
	if sessionID != "" {
		w.Header().Set("X-Session-ID", sessionID)
	}

	w.Header().Set("Content-Type", handler.ContentType())
	w.WriteHeader(http.StatusOK)
	w.Write(responseData)
}

// ExecuteStream handles SSE streaming execution
func (a *API) ExecuteStream(w http.ResponseWriter, r *http.Request) {
	var req ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Prompt == "" {
		Error(w, http.StatusBadRequest, "Prompt is required")
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		Error(w, http.StatusInternalServerError, "SSE not supported")
		return
	}

	// Generate conversation ID
	conversationID := uuid.New().String()

	// Get response handler
	handlerName := req.Handler
	if handlerName == "" {
		handlerName = a.config.ResponseHandler
	}
	handler := a.responses.Get(handlerName)

	// Subscribe to events
	eventCh := a.executor.Subscribe(conversationID)
	defer a.executor.Unsubscribe(conversationID, eventCh)

	// Start execution in background
	go func() {
		opts := claude.ExecuteOptions{
			Prompt:       req.Prompt,
			SessionID:    req.SessionID,
			SystemPrompt: req.SystemPrompt,
			AllowedTools: req.AllowedTools,
			Environment:  req.Environment,
			MCPConfig:    req.MCPConfig,
		}
		a.executor.Execute(r.Context(), conversationID, opts)
	}()

	// Stream events
	for {
		select {
		case event, ok := <-eventCh:
			if !ok {
				return
			}

			data, err := handler.FormatEvent(event)
			if err != nil {
				log.Error().Err(err).Msg("Failed to format event")
				continue
			}

			// Send SSE event
			w.Write([]byte("data: "))
			w.Write(data)
			w.Write([]byte("\n\n"))
			flusher.Flush()

			if event.Type == claude.EventEnd || event.Type == claude.EventError {
				return
			}

		case <-r.Context().Done():
			return
		}
	}
}

// ListHandlers returns available response handlers
func (a *API) ListHandlers(w http.ResponseWriter, r *http.Request) {
	handlers := a.responses.List()
	JSON(w, http.StatusOK, map[string]interface{}{
		"handlers": handlers,
		"default":  a.config.ResponseHandler,
	})
}

// JSON writes a JSON response
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Error writes an error response
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]interface{}{
		"error":   true,
		"message": message,
	})
}
