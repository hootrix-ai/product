package knowledgeclient

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// FormatContextBlock renders vector search hits for LLM system/tool context (not user UI).
func FormatContextBlock(hits []Hit) string {
	if len(hits) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<retrieved_knowledge>\n")
	for i, h := range hits {
		c := h.Chunk
		citeID := fmt.Sprintf("%d", i+1)
		header := strings.TrimSpace(c.Section)
		fmt.Fprintf(&b, "[cite:%s] %s — %s\n", citeID, strings.TrimSpace(c.Title), strings.TrimSpace(c.URL))
		if header != "" {
			fmt.Fprintf(&b, "Section: %s\n", header)
		}
		if h.Score > 0 {
			fmt.Fprintf(&b, "Score: %.3f\n", h.Score)
		}
		snip := snippetRunes(c.Text, 400)
		if snip != "" {
			fmt.Fprintf(&b, "%s\n", snip)
		}
		if c.Source == SourceClawHubSkills {
			owner := strings.TrimSpace(c.Owner)
			if owner == "" {
				owner = "openclaw"
			}
			if slug := strings.TrimSpace(c.Slug); slug != "" {
				fmt.Fprintf(&b, "Install: clawhub install %s/%s\n", owner, slug)
			}
		}
		if c.Source == SourceClawHubPlugins {
			owner := strings.TrimPrefix(strings.TrimSpace(c.Owner), "@")
			if slug := strings.TrimSpace(c.Slug); slug != "" {
				fmt.Fprintf(&b, "Install: clawhub install @%s/%s\n", owner, slug)
			}
		}
		b.WriteString("\n")
	}
	b.WriteString("</retrieved_knowledge>")
	return b.String()
}

func snippetRunes(text string, maxRunes int) string {
	text = strings.TrimSpace(text)
	if text == "" || maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(text) <= maxRunes {
		return text
	}
	runes := []rune(text)
	return strings.TrimSpace(string(runes[:maxRunes])) + "…"
}
