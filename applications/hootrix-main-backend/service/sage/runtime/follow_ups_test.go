package runtime

import (
	"testing"

	"hootrix-main-backend/service/sage/followups"
)

func TestIsValidFollowUpQuestion(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"Top 4 trace 的 input token 主要来自哪些 span？", true},
		{"缓存策略：对同一数据源做缓存", false},
		{"压缩 history 到最近 6 轮", false},
		{"能否分析重复 subreddit 请求？", true},
		{"Which spans have the highest token usage?", true},
	}
	for _, tc := range cases {
		if got := isValidFollowUpQuestion(tc.text); got != tc.want {
			t.Fatalf("isValidFollowUpQuestion(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestIsFollowUpQuestion(t *testing.T) {
	if !isFollowUpQuestion("Top 4 的 input token 占比如何？") {
		t.Fatal("expected question")
	}
	if isFollowUpQuestion("请继续：缓存策略：对重复请求做缓存") {
		t.Fatal("strategy title should not qualify")
	}
}

func TestCleanListItem_stripsInlineMarkdown(t *testing.T) {
	got := followups.CleanListItem("**缓存策略**：对同一数据源做缓存")
	if stringsContains(got, "**") {
		t.Fatalf("expected no markdown markers, got %q", got)
	}
}

func stringsContains(s, sub string) bool {
	return indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
