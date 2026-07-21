package citations

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
)

// Merge deduplicates citations by URL and assigns sequential IDs.
func Merge(existing, add []knowledgeclient.Citation) []knowledgeclient.Citation {
	seen := make(map[string]struct{})
	var merged []knowledgeclient.Citation
	for _, list := range [][]knowledgeclient.Citation{existing, add} {
		for _, c := range list {
			url := strings.TrimSpace(c.URL)
			if url == "" {
				continue
			}
			if _, ok := seen[url]; ok {
				continue
			}
			seen[url] = struct{}{}
			merged = append(merged, c)
		}
	}
	for i := range merged {
		merged[i].ID = fmt.Sprintf("%d", i+1)
	}
	return merged
}

// Snippet trims text to maxRunes for citation display.
func Snippet(text string, maxRunes int) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if len(text) <= maxRunes {
		return text
	}
	if maxRunes <= 0 {
		return text
	}
	return text[:maxRunes] + "…"
}
