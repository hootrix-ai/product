package llm

import (
	"fmt"
	"strings"
)

// EnsureToolCallIDs assigns stable synthetic IDs when the model omits tool call ids.
func EnsureToolCallIDs(calls []ToolCall) []ToolCall {
	if len(calls) == 0 {
		return calls
	}
	out := make([]ToolCall, len(calls))
	for i, call := range calls {
		out[i] = call
		if strings.TrimSpace(out[i].ID) == "" {
			out[i].ID = syntheticToolCallID(out[i].Name, i+1)
		}
	}
	return out
}

// NormalizeChatMessages repairs assistant/tool linkage before OpenAI-compatible requests.
// Some gateways strip empty tool_call_id fields, which surfaces as 400 invalid_request_error.
func NormalizeChatMessages(msgs []ChatMessage) []ChatMessage {
	if len(msgs) == 0 {
		return msgs
	}
	out := make([]ChatMessage, len(msgs))
	copy(out, msgs)

	pendingIDs := make([]string, 0, 4)
	for i := range out {
		role, _ := out[i]["role"].(string)
		switch role {
		case "assistant":
			pendingIDs = pendingIDs[:0]
			forEachRawToolCall(out[i]["tool_calls"], func(call map[string]any, j int) {
				id, _ := call["id"].(string)
				if strings.TrimSpace(id) == "" {
					id = syntheticToolCallID(toolCallNameFromRaw(call), j+1)
					call["id"] = id
				}
				pendingIDs = append(pendingIDs, id)
			})
		case "tool":
			id, hasID := out[i]["tool_call_id"].(string)
			if !hasID || strings.TrimSpace(id) == "" {
				if len(pendingIDs) > 0 {
					out[i]["tool_call_id"] = pendingIDs[0]
					pendingIDs = pendingIDs[1:]
				} else {
					out[i]["tool_call_id"] = fmt.Sprintf("call_tool_msg_%d", i+1)
				}
			}
		}
	}
	return out
}

// CompactToolTranscript removes assistant tool_calls + tool messages and folds observations
// into a single user block. Used as a fallback when providers reject malformed tool protocol.
func CompactToolTranscript(msgs []ChatMessage) []ChatMessage {
	if len(msgs) == 0 {
		return msgs
	}
	out := make([]ChatMessage, 0, len(msgs)+1)
	observations := make([]string, 0, 4)
	for _, msg := range msgs {
		role, _ := msg["role"].(string)
		switch role {
		case "tool":
			if content, _ := msg["content"].(string); strings.TrimSpace(content) != "" {
				observations = append(observations, strings.TrimSpace(content))
			}
		case "assistant":
			if _, hasTools := msg["tool_calls"]; hasTools {
				content, _ := msg["content"].(string)
				if strings.TrimSpace(content) == "" {
					continue
				}
			}
			out = append(out, msg)
		default:
			out = append(out, msg)
		}
	}
	if len(observations) > 0 {
		block := "<tool_observations>\n" + strings.Join(observations, "\n\n") + "\n</tool_observations>"
		out = append(out, ChatMessage{
			"role":    "user",
			"content": block + "\n\nContinue from these tool observations. Do not repeat failed tool protocol.",
		})
	}
	return out
}

// IsRecoverableMessageFormatError reports LLM 400s caused by malformed chat/tool message payloads.
func IsRecoverableMessageFormatError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "400") && !strings.Contains(msg, "invalid_request_error") {
		return false
	}
	needles := []string{
		"tool_call_id",
		"tool_calls",
		"deserialize",
		"messages[",
		"invalid type",
		"missing field",
	}
	for _, needle := range needles {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

func forEachRawToolCall(raw any, fn func(call map[string]any, index int)) {
	switch calls := raw.(type) {
	case []any:
		for j, item := range calls {
			call, ok := item.(map[string]any)
			if !ok {
				continue
			}
			fn(call, j)
		}
	case []map[string]any:
		for j, call := range calls {
			fn(call, j)
		}
	}
}

func syntheticToolCallID(name string, seq int) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "tool"
	}
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			return r
		default:
			return '_'
		}
	}, name)
	return fmt.Sprintf("call_%s_%d", name, seq)
}

func toolCallNameFromRaw(call map[string]any) string {
	fn, ok := call["function"].(map[string]any)
	if !ok {
		return ""
	}
	name, _ := fn["name"].(string)
	return name
}
