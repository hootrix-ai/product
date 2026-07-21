package runtime

import (
	"strings"
	"testing"

	"hootrix-main-backend/service/sage/collector"
	"hootrix-main-backend/service/sage/tools"
)

func TestToolResultMap_collectorStruct(t *testing.T) {
	resp := &collector.DailyCostResponse{
		TotalTokens: 2355596,
		TokensByDay: []collector.DayTokens{
			{Day: "2026-06-12", Tokens: 634786},
			{Day: "2026-06-14", Tokens: 1096206},
		},
	}
	m := toolResultMap(resp)
	if m == nil {
		t.Fatal("expected map from collector struct")
	}
	if intFromStructuredPayload(m["total_tokens"]) != 2355596 {
		t.Fatalf("total_tokens = %v", m["total_tokens"])
	}
	days, ok := m["tokens_by_day"].([]any)
	if !ok || len(days) != 2 {
		t.Fatalf("tokens_by_day = %#v", m["tokens_by_day"])
	}
}

func TestStructuredToolResultPrompt_dailyCostNotNull(t *testing.T) {
	resp := &collector.DailyCostResponse{
		TotalTokens: 100,
		TokensByDay: []collector.DayTokens{{Day: "2026-06-12", Tokens: 100}},
	}
	prompt := structuredToolResultPrompt(tools.NameDailyCost, toolResultMap(resp))
	if strings.Contains(prompt, "null") {
		t.Fatalf("prompt should include JSON payload, got %q", prompt)
	}
	if !strings.Contains(prompt, "total_tokens") {
		t.Fatalf("prompt missing total_tokens: %q", prompt)
	}
}

func TestStructuredAnswerContradictsToolData_dailyCost(t *testing.T) {
	payload := map[string]any{
		"total_tokens": float64(2355596),
		"tokens_by_day": []any{
			map[string]any{"day": "2026-06-12", "tokens": float64(634786)},
		},
	}
	bad := "当前工作区暂未查询到最近 60 天的 Token 消耗数据。"
	if !structuredAnswerContradictsToolData(tools.NameDailyCost, bad, payload) {
		t.Fatal("expected contradiction when LLM denies data but payload has rows")
	}
	good := "最近 60 天合计约 235.6 万 Token，按天如下。"
	if structuredAnswerContradictsToolData(tools.NameDailyCost, good, payload) {
		t.Fatal("valid summary should not be treated as contradiction")
	}
}

func TestStructuredFallbackAnswer_dailyCost(t *testing.T) {
	answer := structuredFallbackAnswer("zh-CN", tools.NameDailyCost, map[string]any{
		"total_tokens": float64(2355596),
		"tokens_by_day": []any{
			map[string]any{"day": "2026-06-12", "tokens": float64(634786)},
			map[string]any{"day": "2026-06-14", "tokens": float64(1096206)},
		},
	})
	if answer == "" {
		t.Fatal("expected daily cost fallback")
	}
	if !strings.Contains(answer, "235.6万") || !strings.Contains(answer, "2026-06-12") {
		t.Fatalf("unexpected fallback: %q", answer)
	}
}
