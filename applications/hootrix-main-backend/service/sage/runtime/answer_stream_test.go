package runtime

import (
	"context"
	"strings"
	"testing"
)

func TestEmitAnswerDeltasChunksContent(t *testing.T) {
	long := strings.Repeat("字", 40)
	var deltas []string
	emit := func(event string, data any) error {
		if event != "text_delta" {
			t.Fatalf("unexpected event %q", event)
		}
		m := data.(map[string]any)
		deltas = append(deltas, m["delta"].(string))
		return nil
	}
	if err := emitAnswerDeltas(emit, long); err != nil {
		t.Fatal(err)
	}
	if len(deltas) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(deltas))
	}
	if strings.Join(deltas, "") != long {
		t.Fatalf("chunk join mismatch")
	}
}

func TestFinishStreamedAnswerNilState(t *testing.T) {
	meta := &StreamMeta{}
	var deltas []string
	emit := func(event string, data any) error {
		if event == "text_delta" {
			m := data.(map[string]any)
			deltas = append(deltas, m["delta"].(string))
		}
		return nil
	}
	agent := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN"}
	if err := agent.finishStreamedAnswer(context.Background(), emit, meta, chatCtx, "test", "fallback reply", nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(deltas) == 0 {
		t.Fatal("expected streamed fallback answer")
	}
	if meta.FindStep("generate_reply") == nil {
		t.Fatal("expected generate_reply step")
	}
}

func TestPublishAnswerToClientAppendsSuffix(t *testing.T) {
	var events []string
	emit := func(event string, _ any) error {
		events = append(events, event)
		return nil
	}
	if err := publishAnswerToClient(emit, "Hello", "Hello world"); err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 || events[0] == "text_reset" {
		t.Fatalf("expected suffix deltas without reset, got %v", events)
	}
}
