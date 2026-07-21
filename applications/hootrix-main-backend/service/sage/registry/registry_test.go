package registry_test

import (
	"testing"

	"hootrix-main-backend/service/sage/registry"
)

func TestLoadEmbedded(t *testing.T) {
	r, err := registry.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Skills) == 0 {
		t.Fatal("expected skills in catalog")
	}
	if len(r.Playbooks) == 0 {
		t.Fatal("expected playbooks in catalog")
	}
	if len(r.BusinessPlaybooks) == 0 {
		t.Fatal("expected business playbooks in catalog")
	}
}

func TestBestBusinessPlaybook(t *testing.T) {
	r, err := registry.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	bp := r.BestBusinessPlaybook("please review this pull request diff", "RuleRepeatedToolCalls", "openclaw")
	if bp == nil {
		t.Fatal("expected pr_review_workflow_v1")
	}
	if bp.ID != "pr_review_workflow_v1" {
		t.Fatalf("got %s", bp.ID)
	}
	steps := r.BusinessStepsFor(bp, "zh-CN", registry.TemplateVars{AgentID: "main"})
	if len(steps) < 2 {
		t.Fatalf("expected skill+prompt steps, got %d", len(steps))
	}
}

func TestMatchSkills(t *testing.T) {
	r, err := registry.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	matches := r.MatchSkills("please review this pull request diff", nil)
	if len(matches) == 0 {
		t.Fatal("expected code-review match")
	}
}

func TestStepsForContextBloat(t *testing.T) {
	r, err := registry.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	steps := r.StepsFor("RuleContextBloat", "openclaw", "zh-CN", registry.TemplateVars{
		BloatSpanName: "read", BloatSpanKind: "TOOL", BloatSpanTokens: 50000, BloatSpanSharePct: 42,
	})
	if len(steps) == 0 {
		t.Fatal("expected registry steps")
	}
	if steps[0].Payload == "" || !contains(steps[0].Payload, "read") {
		t.Fatalf("expected bloat span in payload: %q", steps[0].Payload)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
