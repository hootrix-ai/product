package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/stream"
)

func TestProductCitationFallbackAnswer_createSkill(t *testing.T) {
	meta := &StreamMeta{
		Citations: []stream.Citation{{
			Title:   "Authoring Skills",
			URL:     "https://docs.openclaw.ai/skills",
			Snippet: "Create a SKILL.md in your skills directory.",
		}},
	}
	got := productCitationFallbackAnswer(ChatContext{Locale: "zh-CN", Intent: "create_skill"}, meta)
	if got == "" {
		t.Fatal("expected citation fallback")
	}
	if !strings.Contains(got, "SKILL.md") {
		t.Fatalf("unexpected: %s", got)
	}
}
