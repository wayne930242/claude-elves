package claude

import (
	"strings"
	"time"
)

// parseStreamMessage converts a stream-json message to an Event
func parseStreamMessage(msg map[string]interface{}, content *strings.Builder) *Event {
	msgType, _ := msg["type"].(string)

	switch msgType {
	case "assistant":
		text, _ := msg["message"].(map[string]interface{})["content"].([]interface{})
		if len(text) > 0 {
			if textBlock, ok := text[0].(map[string]interface{}); ok {
				if t, ok := textBlock["text"].(string); ok {
					content.WriteString(t)
					return &Event{
						Type:      EventAssistant,
						Content:   t,
						SessionID: extractSessionID(msg),
						Timestamp: time.Now(),
					}
				}
			}
		}

	case "content_block_delta":
		if delta, ok := msg["delta"].(map[string]interface{}); ok {
			if text, ok := delta["text"].(string); ok {
				content.WriteString(text)
				return &Event{
					Type:      EventAssistant,
					Content:   text,
					Timestamp: time.Now(),
				}
			}
		}

	case "tool_use":
		return &Event{
			Type:      EventTool,
			ToolName:  getString(msg, "name"),
			ToolInput: getMap(msg, "input"),
			Timestamp: time.Now(),
		}

	case "tool_result":
		return &Event{
			Type:       EventToolResult,
			ToolName:   getString(msg, "tool_name"),
			ToolOutput: msg["content"],
			Timestamp:  time.Now(),
		}

	case "thinking":
		return &Event{
			Type:      EventThinking,
			Content:   getString(msg, "thinking"),
			Timestamp: time.Now(),
		}

	case "result":
		return &Event{
			Type:      EventEnd,
			SessionID: extractSessionID(msg),
			Metadata: map[string]interface{}{
				"cost_usd":     msg["cost_usd"],
				"duration_ms":  msg["duration_ms"],
				"input_tokens": msg["num_turns"],
			},
			Timestamp: time.Now(),
		}

	case "error":
		return &Event{
			Type:      EventError,
			Error:     getString(msg, "error"),
			Timestamp: time.Now(),
		}
	}

	return nil
}

// extractSessionID extracts session ID from message
func extractSessionID(msg map[string]interface{}) string {
	if session, ok := msg["session_id"].(string); ok {
		return session
	}
	if result, ok := msg["result"].(map[string]interface{}); ok {
		if session, ok := result["session_id"].(string); ok {
			return session
		}
	}
	return ""
}

// getString safely extracts a string from a map
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// getMap safely extracts a map from a map
func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}
