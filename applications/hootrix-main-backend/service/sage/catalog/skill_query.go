package catalog

import (
	"strings"
	"unicode"
)

// NormalizeSkillSearchQuery strips catalog noise and expands Chinese topics for ClawHub search.
// Mirrors hootrix-knowledge/internal/knowledge/skill_search_query.go for Sage fallback paths.
func NormalizeSkillSearchQuery(query string) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return "skill"
	}
	for _, item := range chineseSkillTopicExpansions {
		if strings.Contains(query, item.trigger) {
			return strings.Join(dedupeStrings(item.terms), " ")
		}
	}
	cleaned := stripSkillCatalogNoise(query)
	if cleaned == "" {
		return "skill"
	}
	return cleaned
}

var skillSearchNoisePhrases = []string{
	"openclaw skills install",
	"skills install",
	"skill catalog",
	"skills catalog",
	"openclaw skill",
	"clawhub skill",
	"clawhub skills",
	"skill 目录",
	"skills 目录",
	"有哪些",
	"相关的",
	"有什么",
	"recommend",
	"recommended",
	"related",
	"skills",
	"skill",
	"技能",
	"clawhub",
	"openclaw",
	"catalog",
	"目录",
	"install",
	"安装",
	"推荐",
	"plugin",
	"plugins",
	"插件",
}

var chineseSkillTopicExpansions = []struct {
	trigger string
	terms   []string
}{
	{trigger: "邮件发送", terms: []string{"send email", "email", "smtp", "mail"}},
	{trigger: "发邮件", terms: []string{"send email", "email", "smtp", "mail"}},
	{trigger: "发信", terms: []string{"send email", "email", "smtp", "mail"}},
	{trigger: "邮件", terms: []string{"email", "mail", "smtp", "inbox"}},
	{trigger: "邮箱", terms: []string{"email", "mail inbox", "mailbox"}},
	{trigger: "天气", terms: []string{"weather", "forecast"}},
	{trigger: "浏览器", terms: []string{"browser", "web automation", "scrape"}},
	{trigger: "网页", terms: []string{"web", "browser", "scrape"}},
	{trigger: "搜索", terms: []string{"web search", "search"}},
	{trigger: "日历", terms: []string{"calendar", "schedule"}},
	{trigger: "github", terms: []string{"github", "git"}},
	{trigger: "数据库", terms: []string{"database", "sql"}},
	{trigger: "图片", terms: []string{"image", "photo"}},
}

func stripSkillCatalogNoise(query string) string {
	lower := strings.ToLower(query)
	for _, phrase := range skillSearchNoisePhrases {
		lower = strings.ReplaceAll(lower, strings.ToLower(phrase), " ")
	}
	return strings.TrimSpace(collapseSpaces(lower))
}

func collapseSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(r)
		prevSpace = false
	}
	return strings.TrimSpace(b.String())
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
	}
	return out
}
