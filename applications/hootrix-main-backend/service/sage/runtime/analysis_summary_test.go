package runtime

import (
	"strings"
	"testing"
)

func TestFormatFindingsMarkdown_bestFixPatch(t *testing.T) {
	md := formatFindingsMarkdown("zh-CN", map[string]any{
		"job_done":   true,
		"job_status": "succeeded",
		"findings": []map[string]any{{
			"title":                "单次任务 token 消耗偏高",
			"confidence":           0.82,
			"root_cause":           "thinking 档位过高导致推理 token 膨胀",
			"strategy_summary":     "在 openclaw.json 降低 thinking 档位",
			"primary_lever":        "config",
			"best_fix_description": "降低 thinking 档位",
			"best_fix_patch":       `{"routing":{"default":{"thinking":"minimal"}}}`,
		}},
	})
	if !strings.Contains(md, "## 结论") || !strings.Contains(md, "## 建议") {
		t.Fatalf("expected structured report: %s", md)
	}
	if !strings.Contains(md, "最优修复") || !strings.Contains(md, "thinking") {
		t.Fatalf("expected optimal fix block: %s", md)
	}
	if !strings.Contains(md, "```yaml") {
		t.Fatalf("expected yaml code block: %s", md)
	}
	if !strings.Contains(md, "<ActionPlan") {
		t.Fatalf("expected ActionPlan block: %s", md)
	}
}

func TestFindingsHaveActionableFixes(t *testing.T) {
	if FindingsHaveActionableFixes(nil) {
		t.Fatal("nil should be false")
	}
	ok := map[string]any{
		"job_done": true,
		"findings": []map[string]any{{"best_fix_patch": "x"}},
	}
	if !FindingsHaveActionableFixes(ok) {
		t.Fatal("expected true for patch")
	}
}

func TestAnswerIsTooConceptual(t *testing.T) {
	if !AnswerIsTooConceptual("建议检查 System Prompt 是否配置正确") {
		t.Fatal("expected conceptual")
	}
	if AnswerIsTooConceptual("编辑配置：\n```\n{}\n```") {
		t.Fatal("patch should not be conceptual")
	}
}

func TestBuildOverallActionPlan_skipsInvestigationOnlyFinding(t *testing.T) {
	plan := buildOverallActionPlan([]map[string]any{{
		"title":                "prompt token 异常偏高",
		"confidence":           0.7,
		"primary_lever":        "ops",
		"strategy_summary":     "检查该 workspace 近期同类型 trace 的 prompt_tokens 分布",
		"strategy_directions":  []string{"Ops: 检查 workspace trace 分布"},
	}}, true)
	if plan != "" {
		t.Fatalf("expected empty plan for investigation-only finding, got: %s", plan)
	}
}

func TestStripInvalidActionPlanBlocks_removesHootrixObservability(t *testing.T) {
	raw := "## 建议\n\n1. 排查\n\n<ActionPlan category=\"Ops\">\n检查该 workspace（daily_reddit_digest）近期 5-10 条同类型 trace 的 prompt_tokens 分布。\n</ActionPlan>"
	got := stripInvalidActionPlanBlocks(raw)
	if strings.Contains(strings.ToLower(got), "actionplan") {
		t.Fatalf("expected ActionPlan removed: %s", got)
	}
	if !strings.Contains(got, "## 建议") {
		t.Fatalf("expected prose preserved: %s", got)
	}
}

func TestStripInvalidActionPlanBlocks_keepsAgentFix(t *testing.T) {
	raw := "<ActionPlan category=\"Config\">\n请编辑 ~/.openclaw/openclaw.json，将 thinking 设为 minimal。\n</ActionPlan>"
	got := stripInvalidActionPlanBlocks(raw)
	if !strings.Contains(got, "<ActionPlan") {
		t.Fatalf("expected agent ActionPlan kept: %s", got)
	}
}

func TestAnswerHasActionableFixes_ignoresHootrixActionPlan(t *testing.T) {
	answer := "<ActionPlan category=\"Ops\">检查 workspace trace 的 prompt_tokens 分布</ActionPlan>"
	if AnswerHasActionableFixes(answer) {
		t.Fatal("hootrix ActionPlan should not count as actionable fix")
	}
}
