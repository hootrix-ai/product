package runtime

import "testing"

func TestSyncClientAnswerSkipsResyncWhenSanitizedContentMatches(t *testing.T) {
	state := &streamRoundState{}
	state.answerLiveOnClient = true
	state.answerBuffer.WriteString("Hello **world**")

	var events []string
	emit := func(event string, _ any) error {
		events = append(events, event)
		return nil
	}

	if err := syncClientAnswer(emit, state, "Hello **world**"); err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected no resync events, got %v", events)
	}
	if !state.answerLiveOnClient {
		t.Fatal("expected live answer to remain on client")
	}
}

func TestSyncClientAnswerUsesIncrementalDeltasWhenContentChanges(t *testing.T) {
	state := &streamRoundState{}
	state.answerLiveOnClient = true
	state.answerBuffer.WriteString("draft")

	var events []string
	emit := func(event string, _ any) error {
		events = append(events, event)
		return nil
	}

	if err := syncClientAnswer(emit, state, "final answer"); err != nil {
		t.Fatal(err)
	}
	if len(events) < 2 || events[0] != "text_reset" {
		t.Fatalf("expected text_reset then deltas, got %v", events)
	}
	deltaCount := 0
	for _, e := range events {
		if e == "text_delta" {
			deltaCount++
		}
	}
	if deltaCount == 0 {
		t.Fatalf("expected text_delta chunks, got %v", events)
	}
}

func TestSyncClientAnswerRepublishesWhenRawContainsPseudoToolMarkup(t *testing.T) {
	state := &streamRoundState{}
	state.answerLiveOnClient = true
	state.answerBuffer.WriteString("让我获取详情。\n<tool_call><tool name=\"x\"></tool></tool_call>")

	var events []string
	emit := func(event string, _ any) error {
		events = append(events, event)
		return nil
	}

	if err := syncClientAnswer(emit, state, "让我获取详情。"); err != nil {
		t.Fatal(err)
	}
	if len(events) < 2 || events[0] != "text_reset" {
		t.Fatalf("expected text_reset republish, got %v", events)
	}
}
