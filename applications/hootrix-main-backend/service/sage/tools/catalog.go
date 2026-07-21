package tools

// catalogEntry describes one tool for ranking (derived from Definition).
type catalogEntry struct {
	Name       string
	Family     Family
	ScopedOnly bool
	Keywords   []string
	NeedsCache bool
}

func catalog() []catalogEntry {
	defs := definitions()
	out := make([]catalogEntry, len(defs))
	for i, d := range defs {
		out[i] = catalogEntry{
			Name:       d.Name,
			Family:     d.Family,
			ScopedOnly: d.ScopedOnly,
			Keywords:   d.Keywords,
			NeedsCache: d.NeedsCache,
		}
	}
	return out
}

func catalogByName() map[string]catalogEntry {
	out := make(map[string]catalogEntry, len(catalog()))
	for _, e := range catalog() {
		out[e.Name] = e
	}
	return out
}

func toolsInFamilies(families map[Family]float32, scoped bool) []string {
	allowed := make(map[Family]struct{})
	for f, score := range families {
		if score > 0 {
			allowed[f] = struct{}{}
		}
	}
	var names []string
	for _, e := range catalog() {
		if e.ScopedOnly && !scoped {
			continue
		}
		if _, ok := allowed[e.Family]; !ok {
			continue
		}
		names = append(names, e.Name)
	}
	return names
}
