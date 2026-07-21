package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/turn"
)

func TestBuildAutonomousMessages_skipsOverviewOnFollowUp(t *testing.T) {
	ov := &scopeOverview{JSON: `{"trace_id":"abc"}`, Tier: "FULL"}
	history := []map[string]string{
		{"role": "user", "content": "first question"},
		{"role": "assistant", "content": "first answer"},
	}
	msgs := buildAutonomousMessages(ChatContext{Locale: "zh-CN", ThreadKey: "t1"}, history, "怎么 安装 openclaw ?", ov, "", buildPromptContext(ChatContext{Locale: "zh-CN", ThreadKey: "t1"}, "怎么 安装 openclaw ?", turn.ExecutionPlan{}, nil, promptLoopInput{}))
	if len(msgs) < 2 {
		t.Fatalf("expected messages, got %d", len(msgs))
	}
	last, _ := msgs[len(msgs)-1]["content"].(string)
	if last != "怎么 安装 openclaw ?" {
		t.Fatalf("follow-up user message should not embed overview, got %q", last)
	}
}

func TestBuildAutonomousMessages_embedsOverviewOnOpeningTurn(t *testing.T) {
	ov := &scopeOverview{JSON: `{"trace_id":"abc"}`, Tier: "FULL"}
	msgs := buildAutonomousMessages(ChatContext{Locale: "en", ThreadKey: "t1"}, nil, "why slow?", ov, "", buildPromptContext(ChatContext{Locale: "en", ThreadKey: "t1"}, "why slow?", turn.ExecutionPlan{Mode: turn.ModeAgentic}, ov, promptLoopInput{}))
	last, _ := msgs[len(msgs)-1]["content"].(string)
	if last == "why slow?" {
		t.Fatalf("opening turn should embed overview")
	}
	if !strings.Contains(last, "BEGIN OVERVIEW") {
		t.Fatalf("expected overview block in %q", last)
	}
}
