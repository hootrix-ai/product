package citations

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestInjectKnowledgeLinks_addsPillWhenMissing(t *testing.T) {
	citations := []stream.Citation{{
		ID: "1", URL: "https://docs.openclaw.ai/start/getting-started",
		Title: "Getting Started", Brand: "openclaw", Source: "openclaw_docs",
	}}
	answer := "先用 npm 安装 OpenClaw CLI。"
	got := InjectKnowledgeLinks(answer, citations, "zh-CN")
	if !strings.Contains(got, "[OpenClaw](https://docs.openclaw.ai/start/getting-started)") {
		t.Fatalf("expected pill link, got %q", got)
	}
	if !strings.Contains(got, "参考：") {
		t.Fatalf("expected zh prefix, got %q", got)
	}
}

func TestInjectKnowledgeLinks_skipsWhenPresent(t *testing.T) {
	citations := []stream.Citation{{URL: "https://docs.openclaw.ai/a", Brand: "openclaw"}}
	answer := "See [OpenClaw](https://docs.openclaw.ai/a) for details."
	got := InjectKnowledgeLinks(answer, citations, "en")
	if got != answer {
		t.Fatalf("should not modify answer with existing link, got %q", got)
	}
}

func TestShouldAutoInjectKnowledgeLinks_analysisTurn(t *testing.T) {
	if ShouldAutoInjectKnowledgeLinks("analyze", false, true) {
		t.Fatal("analysis turn should skip auto inject")
	}
	if !ShouldAutoInjectKnowledgeLinks("", true, false) {
		t.Fatal("product explainer should allow auto inject")
	}
	if !ShouldAutoInjectKnowledgeLinks("skill_discovery", false, false) {
		t.Fatal("skill discovery should allow auto inject")
	}
}
