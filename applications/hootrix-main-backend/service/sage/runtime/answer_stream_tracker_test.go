package runtime

import "testing"

func TestAnswerStreamTracker_emitDiff(t *testing.T) {
	var deltas []string
	emit := func(event string, data any) error {
		if event == "text_delta" {
			m := data.(map[string]any)
			deltas = append(deltas, m["delta"].(string))
		}
		return nil
	}

	tracker := &answerStreamTracker{}
	tracker.appendRaw("让我获取详情。")
	if err := tracker.emitDiff(emit); err != nil {
		t.Fatal(err)
	}
	tracker.appendRaw("\n<tool_call><tool name=\"x\">")
	if err := tracker.emitDiff(emit); err != nil {
		t.Fatal(err)
	}
	tracker.appendRaw(" trace_id </tool></tool_call>")
	if err := tracker.emitDiff(emit); err != nil {
		t.Fatal(err)
	}

	got := ""
	for _, d := range deltas {
		got += d
	}
	want := "让我获取详情。"
	if got != want && got != want+"\n" {
		t.Fatalf("expected clean cumulative answer %q, got %q", want, got)
	}
}

func TestAnswerStreamTracker_extendsAfterPseudoBlock(t *testing.T) {
	var deltas []string
	emit := func(event string, data any) error {
		if event == "text_delta" {
			m := data.(map[string]any)
			deltas = append(deltas, m["delta"].(string))
		}
		return nil
	}

	tracker := &answerStreamTracker{}
	tracker.appendRaw("前缀\n<FunctionCall> {'tool': 'list_traces'} </FunctionCall>\n")
	_ = tracker.emitDiff(emit)
	tracker.appendRaw("正文")
	if err := tracker.emitDiff(emit); err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, d := range deltas {
		got += d
	}
	if got != "前缀\n\n正文" && got != "前缀\n正文" {
		t.Fatalf("unexpected cumulative answer: %q", got)
	}
}
