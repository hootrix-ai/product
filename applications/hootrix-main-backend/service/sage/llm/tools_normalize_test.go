package llm

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestEnsureToolCallIDs_assignsMissingIDs(t *testing.T) {
	calls := EnsureToolCallIDs([]ToolCall{
		{Name: "get_daily_cost", Arguments: `{"days":30}`},
		{ID: "existing", Name: "get_top_traces", Arguments: `{}`},
	})
	if len(calls) != 2 {
		t.Fatalf("got %d calls", len(calls))
	}
	if calls[0].ID == "" || !strings.HasPrefix(calls[0].ID, "call_get_daily_cost_") {
		t.Fatalf("first id = %q", calls[0].ID)
	}
	if calls[1].ID != "existing" {
		t.Fatalf("second id = %q", calls[1].ID)
	}
}

func TestNormalizeChatMessages_repairsToolCallID_sliceAny(t *testing.T) {
	msgs := NormalizeChatMessages([]ChatMessage{
		{"role": "assistant", "tool_calls": []any{
			map[string]any{
				"id":   "",
				"type": "function",
				"function": map[string]any{
					"name":      "get_daily_cost",
					"arguments": `{"days":30}`,
				},
			},
		}},
		{"role": "tool", "content": `{"rows":[]}`},
	})
	assertNormalizedToolLinkage(t, msgs)
}

func TestNormalizeChatMessages_repairsToolCallID_sliceMap(t *testing.T) {
	msgs := NormalizeChatMessages([]ChatMessage{
		{"role": "assistant", "tool_calls": []map[string]any{
			{
				"id":   "",
				"type": "function",
				"function": map[string]any{
					"name":      "get_daily_cost",
					"arguments": `{"days":30}`,
				},
			},
		}},
		{"role": "tool", "content": `{"rows":[]}`},
	})
	assertNormalizedToolLinkage(t, msgs)
}

func TestCompactToolTranscript_foldsToolResults(t *testing.T) {
	out := CompactToolTranscript([]ChatMessage{
		{"role": "system", "content": "sys"},
		{"role": "user", "content": "question"},
		{"role": "assistant", "tool_calls": []map[string]any{{"id": "c1", "type": "function", "function": map[string]any{"name": "get_daily_cost", "arguments": "{}"}}}},
		{"role": "tool", "tool_call_id": "c1", "content": `{"total":1}`},
	})
	if len(out) != 3 {
		t.Fatalf("got %d messages, want 3", len(out))
	}
	last, _ := out[2]["content"].(string)
	if !strings.Contains(last, `<tool_observations>`) || !strings.Contains(last, `"total":1`) {
		t.Fatalf("unexpected last message: %q", last)
	}
}

func TestIsRecoverableMessageFormatError(t *testing.T) {
	err := errors.New(`llm status 400 (profile "default"): {"error":{"message":"Failed to deserialize the JSON body into the target type: messages[5]: missing field 'tool_call_id'"}}`)
	if !IsRecoverableMessageFormatError(err) {
		t.Fatal("expected recoverable")
	}
	if IsRecoverableMessageFormatError(errors.New("connection reset")) {
		t.Fatal("expected non-recoverable")
	}
}

func assertNormalizedToolLinkage(t *testing.T, msgs []ChatMessage) {
	t.Helper()
	raw, err := json.Marshal(msgs)
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, `"tool_call_id":""`) || !strings.Contains(body, `"tool_call_id":"call_get_daily_cost_1"`) {
		t.Fatalf("unexpected payload: %s", body)
	}
}
