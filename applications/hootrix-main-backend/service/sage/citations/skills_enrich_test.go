package citations

import "testing"

func TestSlugifySkillName(t *testing.T) {
	if got := SlugifySkillName("Caveman"); got != "caveman" {
		t.Fatalf("got %q", got)
	}
	if got := SlugifySkillName("memory-reme"); got != "memory-reme" {
		t.Fatalf("got %q", got)
	}
}

func TestSkillMatchScore(t *testing.T) {
	if got := SkillMatchScore("Caveman", "caveman", "Caveman"); got != 100 {
		t.Fatalf("got %d", got)
	}
	if got := SkillMatchScore("Caveman", "caveman-compress", "Caveman Input Compression"); got != 40 {
		t.Fatalf("got %d", got)
	}
}

func TestExtractSkillNameCandidates_table(t *testing.T) {
	md := `## 技能对比

| skill | 场景 |
| --- | --- |
| caveman | 压缩 |
`
	got := ExtractSkillNameCandidates(md)
	if len(got) == 0 {
		t.Fatal("expected candidates")
	}
}

func TestExtractSkillNameCandidates_skipsAnalysisTable(t *testing.T) {
	md := `## 依据

| 排名 | Span | Tokens | 占比 |
| --- | --- | --- | --- |
| 1 | minimax-m2.5:cloud (主 Agent 首次调用) | 67,635 | 59% |
`
	got := ExtractSkillNameCandidates(md)
	if len(got) != 0 {
		t.Fatalf("expected no skill candidates from analysis table, got %v", got)
	}
}
