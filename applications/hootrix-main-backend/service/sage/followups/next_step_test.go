package followups

import "testing"

func TestShouldSkipNextStep(t *testing.T) {
	cases := []struct {
		user, answer string
		want         bool
	}{
		{"", "answer", true},
		{"hello", "", true},
		{"你好", "你好，有什么可以帮你的？", true},
		{"thanks!", "You're welcome.", true},
		{"768 维向量怎么填 query？", "需要用 embedding 模型向量化…", false},
		{"Why is latency high on trace abc?", "The root cause is…", false},
	}
	for _, tc := range cases {
		if got := ShouldSkipNextStep(tc.user, tc.answer); got != tc.want {
			t.Fatalf("ShouldSkipNextStep(%q, %q) = %v, want %v", tc.user, tc.answer, got, tc.want)
		}
	}
}

func TestParseNextStepItems_validJSON(t *testing.T) {
	raw := `[{"label":"测试零向量","message":"如何用 768 维零向量测试 query？"},{"label":"看 collection 配置","message":"如何查看 collection 的向量配置？"}]`
	items := ParseNextStepItems(raw, "zh-CN")
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Source != "next_step" {
		t.Fatalf("expected next_step source, got %q", items[0].Source)
	}
}

func TestParseNextStepItems_emptyArray(t *testing.T) {
	if got := ParseNextStepItems("[]", "en"); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestParseNextStepItems_rejectsNonQuestions(t *testing.T) {
	raw := `[{"label":"缓存策略","message":"缓存策略：对同一数据源做缓存"}]`
	if got := ParseNextStepItems(raw, "zh-CN"); got != nil {
		t.Fatalf("expected nil for non-question, got %v", got)
	}
}
