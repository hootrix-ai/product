package citations

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"hootrix-main-backend/service/sage/stream"
)

var (
	skillBacktickRE = regexp.MustCompile("`([a-zA-Z][a-zA-Z0-9_-]{1,48})`")
	skillBoldNameRE = regexp.MustCompile(`\*\*([^*\n]{2,48})\*\*`)
)

// ExtractSkillNameCandidates finds skill names mentioned in markdown answer text.
func ExtractSkillNameCandidates(text string) []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" || isNonSkillTableLabel(raw) {
			return
		}
		key := strings.ToLower(raw)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, raw)
	}

	inSkillSection := false
	inSkillTable := false
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		lower := strings.ToLower(trim)
		if strings.Contains(lower, "skill") || strings.Contains(trim, "技能") ||
			strings.Contains(trim, "适用场景") || strings.Contains(lower, "install") ||
			strings.Contains(trim, "安装建议") || strings.Contains(trim, "首选") {
			inSkillSection = true
		}
		if strings.HasPrefix(trim, "## ") && !strings.Contains(lower, "skill") && !strings.Contains(trim, "技能") &&
			!strings.Contains(trim, "建议") && !strings.Contains(trim, "结论") {
			if !strings.Contains(trim, "对比") {
				inSkillSection = false
			}
		}

		if strings.HasPrefix(trim, "|") {
			if isTableSeparatorLine(trim) {
				continue
			}
			cells := parseTableRowCells(trim)
			if len(cells) == 0 {
				continue
			}
			if i+1 < len(lines) && isTableSeparatorLine(strings.TrimSpace(lines[i+1])) {
				inSkillTable = isSkillTableHeader(cells) && !isAnalysisTableHeader(cells)
				continue
			}
			if inSkillTable {
				add(cells[0])
			}
			continue
		}

		inSkillTable = false

		if !inSkillSection && !strings.Contains(line, "|") {
			continue
		}

		for _, m := range skillBacktickRE.FindAllStringSubmatch(line, -1) {
			if len(m) == 2 {
				add(m[1])
			}
		}
		for _, m := range skillBoldNameRE.FindAllStringSubmatch(line, -1) {
			if len(m) == 2 {
				add(m[1])
			}
		}
	}
	return out
}

func isTableSeparatorLine(line string) bool {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return false
	}
	for _, cell := range parseTableRowCells(line) {
		cell = strings.TrimSpace(cell)
		if cell == "" {
			continue
		}
		for _, r := range cell {
			if r != '-' && r != ':' && r != ' ' {
				return false
			}
		}
	}
	return true
}

func parseTableRowCells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	parts := strings.Split(line, "|")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}

func isSkillTableHeader(cells []string) bool {
	for _, c := range cells {
		lower := strings.ToLower(strings.TrimSpace(c))
		if lower == "skill" || lower == "skills" || c == "技能" {
			return true
		}
	}
	return false
}

func isAnalysisTableHeader(cells []string) bool {
	for _, c := range cells {
		lower := strings.ToLower(strings.TrimSpace(c))
		switch lower {
		case "span", "tokens", "token", "latency", "rank", "percentage", "model", "step",
			"duration", "cost", "percent", "占比", "排名", "消耗", "步骤", "延迟", "模型":
			return true
		}
	}
	return false
}

func SkillMatchScore(query, slug, title string) int {
	q := strings.ToLower(strings.TrimSpace(query))
	s := strings.ToLower(strings.TrimSpace(slug))
	t := strings.ToLower(strings.TrimSpace(title))
	if q == "" {
		return 0
	}
	qSlug := SlugifySkillName(query)
	if s == q || t == q {
		return 100
	}
	if qSlug != "" && s == qSlug {
		return 95
	}
	if qSlug != "" && t == qSlug {
		return 90
	}
	if qSlug != "" && strings.HasPrefix(s, qSlug+"-") {
		return 40
	}
	if len(q) >= 4 && strings.Contains(t, q) {
		return 20
	}
	return 0
}

// SkillNameMatches reports whether query matches slug/title strongly enough.
func SkillNameMatches(query, slug, title string) bool {
	return SkillMatchScore(query, slug, title) >= 80
}

// SlugifySkillName converts ASCII skill names to slug form.
func SlugifySkillName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		case r == '-', r == '_':
			b.WriteRune('-')
		case r == ' ':
			b.WriteRune('-')
		default:
			return ""
		}
	}
	return strings.Trim(b.String(), "-")
}

// InjectSkillLinks adds ClawHub pill links after skill mentions in markdown.
func InjectSkillLinks(answer string, hits []stream.SkillHit, displayTitle func(stream.SkillHit) string) string {
	for _, h := range hits {
		pill := fmt.Sprintf("[ClawHub](%s)", h.URL)
		if strings.Contains(answer, h.URL) {
			continue
		}
		names := []string{h.Title, h.Slug}
		if displayTitle != nil {
			names = append(names, displayTitle(h))
		}
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			answer = injectCitationIntoTableRows(answer, name, pill)
			answer = injectCitationAfterMention(answer, name, pill)
		}
	}
	return answer
}

func isNonSkillTableLabel(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	switch lower {
	case "skill", "skills", "技能", "核心能力", "core capabilities", "适用场景", "applicable scenarios",
		"不适用场景", "inapplicable scenarios", "install", "安装", "name", "title":
		return true
	}
	if strings.HasPrefix(s, "---") || strings.Contains(s, "：") && len([]rune(s)) > 24 {
		return true
	}
	for _, r := range s {
		if unicode.Is(unicode.Han, r) && !strings.Contains(s, "-") {
			if lower == "首选" || strings.HasPrefix(s, "首选") {
				return false
			}
		}
	}
	return false
}

func injectCitationIntoTableRows(answer, name, pill string) string {
	escaped := regexp.QuoteMeta(name)
	rowRE := regexp.MustCompile(`(?m)^(\|\s*` + escaped + `\s*\|[^\n]*?)(\s*\|?\s*)$`)
	return rowRE.ReplaceAllStringFunc(answer, func(line string) string {
		if strings.Contains(strings.ToLower(line), "clawhub.ai") || strings.Contains(line, pill) {
			return line
		}
		trimmed := strings.TrimRight(line, " \t|")
		return trimmed + " " + pill + " |"
	})
}

func injectCitationAfterMention(answer, name, pill string) string {
	if strings.Contains(answer, pill) {
		return answer
	}
	markers := []string{
		"首选：" + name,
		"首选: " + name,
		"Primary: " + name,
		"primary: " + name,
		"**" + name + "**",
	}
	for _, m := range markers {
		if strings.Contains(answer, m) && !strings.Contains(answer, m+" "+pill) {
			answer = strings.ReplaceAll(answer, m, m+" "+pill)
		}
	}
	return answer
}
