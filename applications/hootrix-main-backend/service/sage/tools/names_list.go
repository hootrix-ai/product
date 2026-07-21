package tools

// AllNames returns every registered tool name in dispatch order.
func AllNames() []string {
	defs := definitions()
	out := make([]string, len(defs))
	for i, d := range defs {
		out[i] = d.Name
	}
	return out
}

// EnsureInList returns names with extra appended when missing (preserves order, no duplicates).
func EnsureInList(names []string, extra ...string) []string {
	if len(extra) == 0 {
		return names
	}
	seen := make(map[string]struct{}, len(names)+len(extra))
	out := make([]string, 0, len(names)+len(extra))
	for _, n := range names {
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	for _, n := range extra {
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	return out
}
