package citations

import (
	"fmt"
	"strings"

	"hootrix-main-backend/service/sage/knowledgeclient"
	"hootrix-main-backend/service/sage/stream"
)

// MergePublic deduplicates stream citations, preferring non-openclaw skill owners by slug.
func MergePublic(existing, add []stream.Citation) []stream.Citation {
	bySlug := make(map[string]stream.Citation)
	var merged []stream.Citation

	appendOne := func(c stream.Citation) {
		url := strings.TrimSpace(c.URL)
		if url == "" {
			return
		}
		if c.Brand == "clawhub" || c.Source == string(knowledgeclient.SourceClawHubSkills) {
			if slug := strings.TrimSpace(c.Slug); slug != "" {
				if prev, ok := bySlug[slug]; ok {
					if PreferSkillOwner(c.Owner, prev.Owner) {
						bySlug[slug] = c
					}
					return
				}
				bySlug[slug] = c
				return
			}
		}
		merged = append(merged, c)
	}

	for _, list := range [][]stream.Citation{existing, add} {
		for _, c := range list {
			appendOne(c)
		}
	}
	for _, c := range bySlug {
		merged = append(merged, c)
	}
	for i := range merged {
		merged[i].ID = fmt.Sprintf("%d", i+1)
	}
	return merged
}

// PreferSkillOwner reports whether owner a should replace b for the same skill slug.
func PreferSkillOwner(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || strings.EqualFold(a, "openclaw") {
		return false
	}
	if b == "" || strings.EqualFold(b, "openclaw") {
		return true
	}
	return false
}
