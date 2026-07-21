package runtime

import (
	"strings"
	"testing"
)

// accumulateStreamAnswer mirrors controller.accumulateSageStreamAnswer for regression tests.
func accumulateStreamAnswer(acc *strings.Builder, eventType string, data map[string]any) {
	switch eventType {
	case "text_delta", "delta":
		if d, ok := data["delta"].(string); ok {
			acc.WriteString(d)
		}
	case "text_reset":
		acc.Reset()
	case "text_set":
		acc.Reset()
		if t, ok := data["text"].(string); ok {
			acc.WriteString(t)
		}
	}
}

func TestSyncStreamedFinalAnswer_skipsDuplicateAfterLlmStream(t *testing.T) {
	streamed := "## 结论\n\nContext 膨胀是核心问题。\n\n## 依据\n\n| 指标 | 数值 |\n| --- | --- |\n| 总 Token | 115146 |"

	var acc strings.Builder
	emit := func(event string, data any) error {
		m, _ := data.(map[string]any)
		accumulateStreamAnswer(&acc, event, m)
		return nil
	}

	// ensureReportFinalAnswer: discard loop draft, stream report, finalize same text.
	_ = emit("text_reset", map[string]any{})
	if err := emitAnswerDeltas(emit, streamed); err != nil {
		t.Fatal(err)
	}

	state := &streamRoundState{}
	if err := syncStreamedFinalAnswer(emit, state, streamed, streamed); err != nil {
		t.Fatal(err)
	}

	got := acc.String()
	if got != streamed {
		t.Fatalf("persisted answer duplicated or altered:\ngot (%d runes):\n%s\nwant (%d runes):\n%s",
			len(got), got, len(streamed), streamed)
	}
	if strings.Count(got, "## 结论") != 1 {
		t.Fatalf("expected one conclusion section, got %d in %q", strings.Count(got, "## 结论"), got)
	}
}

func TestSyncStreamedFinalAnswer_replacesStreamWithDeterministicReport(t *testing.T) {
	streamed := "## 结论\n\nLLM draft。\n\n## 依据\n\n| 指标 | 数值 |\n| a | 1 |\n\n**关键发现：**\n- x"
	deterministic := "## 结论\n\nContext 膨胀。\n\n## 依据\n\n| 问题 | 根因 | 置信度 |\n| --- | --- | --- |\n| ctx | 重复 history | 90% |\n\n## 建议\n\n1. 裁剪 context"

	var acc strings.Builder
	emit := func(event string, data any) error {
		m, _ := data.(map[string]any)
		accumulateStreamAnswer(&acc, event, m)
		return nil
	}

	_ = emit("text_reset", map[string]any{})
	if err := emitAnswerDeltas(emit, streamed); err != nil {
		t.Fatal(err)
	}

	state := &streamRoundState{}
	if err := syncStreamedFinalAnswer(emit, state, streamed, deterministic); err != nil {
		t.Fatal(err)
	}

	got := acc.String()
	if got != deterministic {
		t.Fatalf("expected deterministic replace, got:\n%s", got)
	}
	if strings.Contains(got, "关键发现") {
		t.Fatal("streamed-only section should not remain after replace")
	}
}

func TestSyncStreamedFinalAnswer_freshRoundStateStillPublishes(t *testing.T) {
	final := "## 结论\n\nfresh answer"
	state := &streamRoundState{}

	var deltas int
	emit := func(event string, _ any) error {
		if event == "text_delta" {
			deltas++
		}
		return nil
	}

	if err := syncStreamedFinalAnswer(emit, state, "", final); err != nil {
		t.Fatal(err)
	}
	if deltas == 0 {
		t.Fatal("expected answer deltas for fresh publish")
	}
	if !state.answerLiveOnClient {
		t.Fatal("expected round state to track live answer")
	}
}
