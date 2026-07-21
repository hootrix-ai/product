package synthesizer

import "testing"

func TestIsInternalWorkingMemoryFinding(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"knowledge hits: 5", true},
		{"knowledge query: daily_reddit_digest configuration memory", true},
		{"doc: OpenClaw memory guide", true},
		{"Top Trace Token 偏高，model=gpt-4", false},
		{"failed traces: 2", false},
	}
	for _, tc := range cases {
		if got := IsInternalWorkingMemoryFinding(tc.line); got != tc.want {
			t.Fatalf("IsInternalWorkingMemoryFinding(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}

func TestSynthesizeFromToolData_filtersInternalMemoryFindings(t *testing.T) {
	md := SynthesizeFromToolData(SynthesizeInput{
		Locale:      "zh-CN",
		UserMessage: "配置 max_history_turns",
		Memory: MemorySnapshot{
			Findings: []string{
				"knowledge hits: 5",
				"knowledge query: memory summary max_history_turns configuration",
			},
		},
	})
	if containsAny(md, "knowledge hits", "knowledge query") {
		t.Fatalf("internal memory leaked into answer:\n%s", md)
	}
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if p != "" && len(s) >= len(p) {
			for i := 0; i+len(p) <= len(s); i++ {
				if s[i:i+len(p)] == p {
					return true
				}
			}
		}
	}
	return false
}

func TestIsAcceptableEvidenceAnswer_rejectsInternalFindingsSection(t *testing.T) {
	bad := "## 主要发现\n\n1. knowledge hits: 5\n2. knowledge query: foo\n\n## 结论\n\nx\n\n## 建议\n\n1. y"
	if IsAcceptableEvidenceAnswer(bad) {
		t.Fatal("expected rejection when findings are internal-only")
	}
}
