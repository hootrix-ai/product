package runtime

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStreamRoundStateStreamsAnswerDeltasLive(t *testing.T) {
	state := &streamRoundState{cotID: "cot-round-1"}
	var deltas []string
	var steps []string
	emit := func(event string, data any) error {
		switch event {
		case "text_delta":
			m, ok := data.(map[string]any)
			if !ok {
				t.Fatalf("unexpected payload type")
			}
			deltas = append(deltas, m["delta"].(string))
		case "step":
			m, ok := data.(map[string]any)
			if !ok {
				t.Fatalf("unexpected step payload type")
			}
			steps = append(steps, m["id"].(string)+":"+m["status"].(string))
		}
		return nil
	}

	meta := &StreamMeta{}
	if err := state.streamAnswerDelta(emit, meta, "zh-CN", "partial ", false); err != nil {
		t.Fatal(err)
	}
	if err := state.streamAnswerDelta(emit, meta, "zh-CN", "answer", false); err != nil {
		t.Fatal(err)
	}
	if strings.Join(deltas, "") != "partial answer" {
		t.Fatalf("expected streamed deltas, got %q", strings.Join(deltas, ""))
	}
	if !state.generateReplyStarted {
		t.Fatal("expected generate reply to start on first delta")
	}
	if len(steps) != 1 || steps[0] != "generate_reply:running" {
		t.Fatalf("unexpected steps: %v", steps)
	}
}

func TestStreamRoundStateDiscardsBufferedAnswerOnToolRound(t *testing.T) {
	state := &streamRoundState{cotID: "cot-round-1"}
	var events []string
	emit := func(event string, data any) error {
		events = append(events, event)
		return nil
	}
	meta := &StreamMeta{}

	_ = state.streamAnswerDelta(emit, meta, "zh-CN", "discarded", false)
	if err := state.discardAnswerBuffer(emit, meta); err != nil {
		t.Fatal(err)
	}

	if state.answerBuffer.Len() != 0 {
		t.Fatal("expected empty buffer after discard")
	}
	if state.generateReplyStarted {
		t.Fatal("expected generate reply to stay off after discard")
	}
	if meta.FindStep("generate_reply") != nil {
		t.Fatal("expected generate_reply step removed after discard")
	}
	if !containsEvent(events, "text_reset") || !containsEvent(events, "step_cancel") {
		t.Fatalf("expected reset events, got %v", events)
	}
	if err := state.flushAnswer(emit, meta, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	if state.generateReplyStarted {
		t.Fatal("expected generate reply to stay off after discard")
	}
}

func TestFinishStreamedAnswerSealsGenerateReplyDuration(t *testing.T) {
	state := &streamRoundState{cotID: "cot-round-1"}
	meta := &StreamMeta{}
	var deltas []string
	emit := func(event string, data any) error {
		if event == "text_delta" {
			m := data.(map[string]any)
			deltas = append(deltas, m["delta"].(string))
		}
		return nil
	}

	state.generateReplyStarted = true
	state.answerLiveOnClient = true
	state.answerStartedAt = time.Now().Add(-1500 * time.Millisecond)
	state.answerBuffer.WriteString("final answer")
	meta.Steps = []StreamStep{{ID: "generate_reply", Label: "generate_reply", Status: "running", Kind: "llm"}}
	meta.StepStartedAt = map[string]time.Time{"generate_reply": state.answerStartedAt}

	agent := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN"}
	if err := agent.finishStreamedAnswer(context.Background(), emit, meta, chatCtx, "test", "final answer", state, nil); err != nil {
		t.Fatal(err)
	}
	if len(deltas) != 0 {
		t.Fatalf("expected no duplicate deltas when answer already live, got %v", deltas)
	}
	step := meta.FindStep("generate_reply")
	if step == nil {
		t.Fatal("expected generate_reply step")
	}
	if step.Status != "done" {
		t.Fatalf("expected done status, got %q", step.Status)
	}
	if step.DurationMs < 1000 {
		t.Fatalf("expected sealed duration >= 1s, got %d", step.DurationMs)
	}
}

func TestFinishStreamedAnswerEmitsAfterDiscard(t *testing.T) {
	state := &streamRoundState{cotID: "cot-round-1"}
	meta := &StreamMeta{}
	var deltas []string
	emit := func(event string, data any) error {
		if event == "text_delta" {
			m := data.(map[string]any)
			deltas = append(deltas, m["delta"].(string))
		}
		return nil
	}

	_ = state.streamAnswerDelta(emit, meta, "zh-CN", "discarded", false)
	if err := state.discardAnswerBuffer(emit, meta); err != nil {
		t.Fatal(err)
	}

	agent := &Agent{}
	chatCtx := ChatContext{Locale: "zh-CN"}
	if err := agent.finishStreamedAnswer(context.Background(), emit, meta, chatCtx, "test", "final answer", state, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(deltas, "") != "discardedfinal answer" {
		t.Fatalf("expected final answer emitted after discard, got %q", strings.Join(deltas, ""))
	}
}

func containsEvent(events []string, want string) bool {
	for _, e := range events {
		if e == want {
			return true
		}
	}
	return false
}
