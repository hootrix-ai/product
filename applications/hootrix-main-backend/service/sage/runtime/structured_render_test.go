package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/tools"
)

func TestStructuredFallbackAnswer_searchSkills(t *testing.T) {
	answer := structuredFallbackAnswer("zh-CN", tools.NameSearchSkills, map[string]any{
		"query":         "发邮件",
		"count":         1,
		"context_block": "<retrieved_skills>\n[skill:1] Email Sender\n</retrieved_skills>",
	})
	if answer == "" {
		t.Fatal("expected non-empty fallback")
	}
	if strings.Contains(answer, "| 名称 |") {
		t.Fatalf("should not render raw table fallback, got %q", answer)
	}
	if !strings.Contains(answer, "候选项") {
		t.Fatalf("expected context-mode fallback message, got %q", answer)
	}
}

func TestStructuredFallbackAnswer_searchSkillsEmpty(t *testing.T) {
	answer := structuredFallbackAnswer("zh-CN", tools.NameSearchSkills, map[string]any{
		"query":         "发邮件",
		"count":         0,
		"context_block": "",
		"message":       "未找到与「发邮件」相关的 Skill。",
	})
	if !strings.Contains(answer, "未在") && !strings.Contains(answer, "未找到") {
		t.Fatalf("expected empty-result message, got %q", answer)
	}
}

func TestHasFailedToolSteps_ignoresPrefetchKnowledge(t *testing.T) {
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "prefetch_knowledge", Kind: "tool", Status: "failed"}},
	}
	if hasFailedToolSteps(meta) {
		t.Fatal("prefetch_knowledge failure should not count as hard tool failure")
	}
}

func TestHasFailedToolSteps_realToolFailure(t *testing.T) {
	meta := &StreamMeta{
		Steps: []StreamStep{{ID: "search_knowledge", Kind: "tool", Status: "failed"}},
	}
	if !hasFailedToolSteps(meta) {
		t.Fatal("expected real tool failure to be detected")
	}
}
