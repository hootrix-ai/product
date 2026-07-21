package runtime

import (
	"strings"
	"testing"
)

func TestExtractSkillNameCandidates_table(t *testing.T) {
	answer := `## 结论
建议 Caveman + memory-reme

| Skill | 核心能力 | 适用场景 |
| --- | --- | --- |
| Caveman | 压缩 | 简单任务 |
| memory-reme | 记忆 | 多轮对话 |
| hawk-memory-v2 | 四层记忆 | 长对话 |
`
	got := extractSkillNameCandidates(answer)
	want := map[string]bool{"Caveman": true, "memory-reme": true, "hawk-memory-v2": true}
	for k := range want {
		found := false
		for _, g := range got {
			if strings.EqualFold(g, k) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %q in %v", k, got)
		}
	}
}

func TestInjectSkillCitationLinks_tableRow(t *testing.T) {
	answer := "| Caveman | 压缩 | 简单任务 |\n"
	hits := []skillHitPublic{{
		Title: "Caveman",
		Slug:  "caveman",
		Owner: "skaravind",
		URL:   "https://clawhub.ai/skaravind/skills/caveman",
	}}
	out := injectSkillCitationLinks(answer, hits)
	if !strings.Contains(out, "[ClawHub](https://clawhub.ai/skaravind/skills/caveman)") {
		t.Fatalf("out=%q", out)
	}
}

func TestSlugifySkillName(t *testing.T) {
	if got := slugifySkillName("Caveman"); got != "caveman" {
		t.Fatalf("got %q", got)
	}
	if got := slugifySkillName("memory-reme"); got != "memory-reme" {
		t.Fatalf("got %q", got)
	}
}

func TestSkillMatchScore_prefersExactSlug(t *testing.T) {
	caveman := skillMatchScore("Caveman", "caveman", "Caveman")
	compress := skillMatchScore("Caveman", "caveman-compress", "Caveman Input Compression")
	if caveman <= compress {
		t.Fatalf("caveman=%d compress=%d want caveman > compress", caveman, compress)
	}
	if caveman < 80 {
		t.Fatalf("caveman score=%d", caveman)
	}
}
