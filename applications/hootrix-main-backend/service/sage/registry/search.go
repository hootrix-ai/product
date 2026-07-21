package registry

import (
	"sort"
	"strings"
	"unicode"
)

// SearchSkills finds catalog skills whose slug, tags, triggers, or titles match query keywords.
func (r *Registry) SearchSkills(query string, limit int) []SkillMatch {
	if r == nil || limit <= 0 {
		return nil
	}
	keywords := searchKeywords(query)
	if len(keywords) == 0 {
		return nil
	}
	scored := make([]SkillMatch, 0, 8)
	for _, sk := range r.Skills {
		score := scoreSkillEntry(sk, keywords)
		if score > 0 {
			scored = append(scored, SkillMatch{Entry: sk, Score: score})
		}
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return scored[i].Entry.Slug < scored[j].Entry.Slug
	})
	if len(scored) > limit {
		scored = scored[:limit]
	}
	return scored
}

func searchKeywords(query string) []string {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	add := func(k string) {
		k = strings.TrimSpace(k)
		if len(k) < 2 {
			return
		}
		if _, ok := seen[k]; ok {
			return
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	add(query)
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			add(buf.String())
			buf.Reset()
		}
	}
	for _, r := range query {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}

func scoreSkillEntry(sk SkillEntry, keywords []string) int {
	score := 0
	fields := []string{
		sk.Slug,
		sk.TitleZH,
		sk.TitleEN,
		sk.RationaleZH,
		sk.RationaleEN,
	}
	fields = append(fields, sk.Tags...)
	fields = append(fields, sk.Triggers...)
	for _, kw := range keywords {
		for _, field := range fields {
			f := strings.ToLower(strings.TrimSpace(field))
			if f == "" {
				continue
			}
			if f == kw {
				score += 3
			} else if strings.Contains(f, kw) {
				score += 1
			}
		}
	}
	return score
}
