package loop

import "testing"

func TestParseAgentPlanJSON(t *testing.T) {
	raw := `{"goal":"Locate root cause","steps":[{"id":1,"description":"Check trace errors","tool_hint":"get_error_summary"},{"id":2,"description":"Write conclusion"}]}`
	plan, err := ParseAgentPlanJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Goal != "Locate root cause" || len(plan.Steps) != 2 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
}

func TestFormatPlanBlock(t *testing.T) {
	plan := AgentPlan{
		Goal: "定位 Root Cause",
		Steps: []StrategyStep{
			{ID: 1, Description: "查 trace", Status: StepPending},
			{ID: 2, Description: "输出结论", Status: StepDone},
		},
	}
	block := FormatPlanBlock(plan, "zh-CN")
	if !containsAll(block, "目标", "策略", "定位 Root Cause", "[pending]", "[done]") {
		t.Fatalf("block = %q", block)
	}
}

func TestLooksLikeConclusion(t *testing.T) {
	if !LooksLikeConclusion("## 结论\n超时因 span X 失败") {
		t.Fatal("expected conclusion detection")
	}
	if LooksLikeConclusion("我来查一下 trace") {
		t.Fatal("plan preamble should not count as conclusion")
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsStr(s, p) {
			return false
		}
	}
	return true
}

func containsStr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
