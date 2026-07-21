package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/turn"
)

func TestCitationTrackerDedup(t *testing.T) {
	tr := newCitationTracker()
	tr.AddHits([]knowledgeclient.Hit{
		{Chunk: knowledgeclient.Chunk{URL: "https://docs.openclaw.ai/a", Title: "A", Text: "x", Source: knowledgeclient.SourceOpenClawDocs}},
		{Chunk: knowledgeclient.Chunk{URL: "https://docs.openclaw.ai/a", Title: "A dup", Text: "y", Source: knowledgeclient.SourceOpenClawDocs}},
	})
	tr.AddCitation(knowledgeclient.Citation{URL: "https://clawhub.ai/o/skills/s", Title: "S", Brand: "clawhub", Source: knowledgeclient.SourceClawHubSkills})
	list := tr.List()
	if len(list) != 2 {
		t.Fatalf("got %d citations", len(list))
	}
}

func TestRoutingProductKnowledge(t *testing.T) {
	got := turn.RefinePlan(ChatContext{Locale: "zh-CN"}, "怎么安装 openclaw？", turn.RouteInput{LLMEnabled: true}, turn.ScopeSignals{})
	if got.Mode != turn.ModeInline {
		t.Fatalf("product install guide should use inline mode, got %q", got.Mode)
	}
	if got.NeedEvidence || got.ResponseKind != turn.ResponseDirect {
		t.Fatalf("product install guide should answer directly: %+v", got)
	}
}
