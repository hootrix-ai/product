package followups

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"hootrix-main-backend/service/sage/stream"
	"hootrix-main-backend/service/sage/turn"
)

const (
	MaxFollowUps            = 4
	maxFollowUpLabelRunes   = 40
	maxFollowUpMessageRunes = 120
)

var (
	numberedListLine   = regexp.MustCompile(`^(?:\d+[.)）、]\s*|\(\d+\)\s*)(.+)$`)
	inlineMarkdownRE   = regexp.MustCompile(`\*+([^*]+)\*+`)
	strategyTitleRE    = regexp.MustCompile(`(?i)^(?:[\p{Han}a-z0-9_\- ]{1,24})(?:策略|strategy|优化|optimization)\s*[：:]`)
	followUpQuestionRE = regexp.MustCompile(`(?i)^(能否|是否|哪些|为什么|怎么|如何|请分析|请对比|请查看|请检查|what|which|why|how|can|could|does|do|is|are)`)
)

// RefinedItem is one LLM-refined follow-up chip.
type RefinedItem struct {
	Label   string `json:"label"`
	Message string `json:"message"`
}

// BuildFromAnswer derives composer chips from question-shaped items in the assistant answer.
func BuildFromAnswer(locale, answerText string) []stream.FollowUp {
	items := ExtractTexts(locale, answerText)
	if len(items) == 0 {
		return nil
	}
	var out []stream.FollowUp
	for i, text := range items {
		if len(out) >= MaxFollowUps {
			break
		}
		text = strings.TrimSpace(text)
		if !IsValidQuestion(text) {
			continue
		}
		label, message := LabelAndMessage(text)
		intent := turn.ClassifyIntent(message, "")
		out = append(out, stream.FollowUp{
			ID:      fmt.Sprintf("answer-%d", i),
			Label:   label,
			Kind:    "send",
			Message: message,
			Intent:  intent,
			Source:  "answer",
		})
	}
	return out
}

// Dedupe removes duplicate follow-up chips and caps at MaxFollowUps.
func Dedupe(items []stream.FollowUp) []stream.FollowUp {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]stream.FollowUp, 0, len(items))
	for _, item := range items {
		key := item.Kind + "\x00" + item.Label + "\x00" + item.Message + "\x00" + item.CopyContent
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
		if len(out) >= MaxFollowUps {
			break
		}
	}
	return out
}

// LabelAndMessage splits a follow-up into short label and full message.
func LabelAndMessage(text string) (label, message string) {
	message = strings.TrimSpace(StripPrefix(text))
	label = message
	if utf8.RuneCountInString(label) > maxFollowUpLabelRunes {
		label = truncateRunes(label, maxFollowUpLabelRunes)
		if !strings.HasSuffix(label, "？") && !strings.HasSuffix(label, "?") {
			label += "…"
		}
	}
	return label, message
}

// StripPrefix removes legacy chip prefixes.
func StripPrefix(msg string) string {
	trimmed := strings.TrimSpace(msg)
	for _, prefix := range []string{"请继续：", "请继续:", "Next: ", "Next:"} {
		if strings.HasPrefix(trimmed, prefix) {
			return strings.TrimSpace(trimmed[len(prefix):])
		}
	}
	return trimmed
}

// IsFollowUpQuestion reports whether a user message looks like a chip follow-up.
func IsFollowUpQuestion(msg string) bool {
	return IsValidQuestion(StripPrefix(msg))
}

// IsValidQuestion reports whether text is suitable as a follow-up chip question.
func IsValidQuestion(text string) bool {
	text = strings.TrimSpace(cleanListItem(text))
	if text == "" || utf8.RuneCountInString(text) < 4 {
		return false
	}
	if utf8.RuneCountInString(text) > maxFollowUpMessageRunes {
		return false
	}
	if strategyTitleRE.MatchString(text) {
		return false
	}
	if strings.HasSuffix(text, "?") || strings.HasSuffix(text, "？") {
		return true
	}
	lower := strings.ToLower(text)
	return followUpQuestionRE.MatchString(lower)
}

// FormatActionableUserMessage passes chip questions through unchanged (legacy prefixes stripped).
func FormatActionableUserMessage(_ string, userMsg string) string {
	return StripPrefix(userMsg)
}

// ShouldRefine skips an extra LLM pass when chips are already session-specific questions.
func ShouldRefine(c turn.Context, ups []stream.FollowUp) bool {
	for _, item := range ups {
		switch item.Source {
		case "skill", "plugin", "deep_analysis", "agent_state", "strategy", "evidence":
			continue
		}
		msg := strings.TrimSpace(item.Message)
		if msg == "" {
			msg = strings.TrimSpace(item.Label)
		}
		if !IsValidQuestion(msg) {
			return true
		}
		if !hasSessionContext(msg, c) {
			return true
		}
	}
	return false
}

func hasSessionContext(msg string, c turn.Context) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return false
	}
	if traceID := strings.TrimSpace(c.TraceID); traceID != "" && strings.Contains(lower, strings.ToLower(traceID)) {
		return true
	}
	markers := []string{
		"trace", "span", "token", "tool", "latency", "延迟", "占比", "轮次", "subagent",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

// ParseRefinedJSON parses LLM output into refined follow-up items.
func ParseRefinedJSON(raw string) ([]RefinedItem, error) {
	raw = strings.TrimSpace(raw)
	if i := strings.Index(raw, "["); i >= 0 {
		if j := strings.LastIndex(raw, "]"); j > i {
			raw = raw[i : j+1]
		}
	}
	var items []RefinedItem
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ExtractTexts pulls follow-up candidate strings from answer markdown sections.
func ExtractTexts(locale, answer string) []string {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return nil
	}
	section := extractMarkdownSection(answer, sectionKeywords(locale))
	if section == "" {
		return nil
	}
	if items := extractActionableListItems(section); len(items) > 0 {
		return dedupeStrings(items)
	}
	if items := extractSubheadingItems(section); len(items) > 0 {
		return dedupeStrings(items)
	}
	return nil
}

func sectionKeywords(locale string) []string {
	zh := locale == "zh-CN" || locale == "zh"
	if zh {
		return []string{"建议", "下一步", "后续行动", "优化建议", "行动项"}
	}
	return []string{"recommendations", "next steps", "action items", "suggested actions", "follow-up"}
}

func extractMarkdownSection(md string, keywords []string) string {
	lines := strings.Split(md, "\n")
	var inSection bool
	var buf strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.TrimSpace(strings.TrimPrefix(trimmed, "##"))
			if sectionHeadingMatches(heading, keywords) {
				inSection = true
				continue
			}
			if inSection {
				break
			}
			continue
		}
		if strings.HasPrefix(trimmed, "# ") && inSection {
			break
		}
		if inSection {
			buf.WriteString(line)
			buf.WriteString("\n")
		}
	}
	return strings.TrimSpace(buf.String())
}

func sectionHeadingMatches(heading string, keywords []string) bool {
	heading = strings.TrimSpace(heading)
	lower := strings.ToLower(heading)
	for _, kw := range keywords {
		kwLower := strings.ToLower(kw)
		if lower == kwLower || strings.Contains(lower, kwLower) {
			return true
		}
	}
	return false
}

func extractActionableListItems(section string) []string {
	var items []string
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if m := numberedListLine.FindStringSubmatch(line); len(m) == 2 {
			items = append(items, cleanListItem(m[1]))
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			items = append(items, cleanListItem(line[2:]))
		}
	}
	return items
}

func extractSubheadingItems(section string) []string {
	var items []string
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "### ") {
			continue
		}
		title := strings.TrimSpace(strings.TrimPrefix(trimmed, "###"))
		if m := numberedListLine.FindStringSubmatch(title); len(m) == 2 {
			title = m[1]
		}
		title = cleanListItem(title)
		if title != "" {
			items = append(items, title)
		}
	}
	return items
}

func cleanListItem(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "*_")
	for strings.Contains(s, "**") || strings.Contains(s, "__") {
		prev := s
		s = inlineMarkdownRE.ReplaceAllString(s, "$1")
		for _, marker := range []string{"**", "__", "*", "_"} {
			s = strings.ReplaceAll(s, marker, "")
		}
		if s == prev {
			break
		}
	}
	return strings.TrimSpace(s)
}

// CleanListItem strips list markdown decoration from a line.
func CleanListItem(s string) string { return cleanListItem(s) }

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max {
			break
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

// TruncateRunes shortens s to max runes.
func TruncateRunes(s string, max int) string { return truncateRunes(s, max) }

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		key := strings.ToLower(strings.TrimSpace(s))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, strings.TrimSpace(s))
	}
	return out
}
