package tools

import "hootrix-main-backend/service/sage/turn"

// Specs returns ranked candidate tool schemas for the LLM (Registry → Retriever → Candidates).
func Specs(in RetrieveInput) []map[string]any {
	return SpecsWithState(in, RetrieveState{})
}

// SpecsWithState returns ranked specs using loop progress for dynamic re-ranking.
func SpecsWithState(in RetrieveInput, state RetrieveState) []map[string]any {
	names := RankToolsWithState(in, state)
	return SpecsForNames(in.Context, in.Plan, names)
}

// SpecsForNames returns tool schemas for explicit names (execution still accepts all registered tools).
func SpecsForNames(c turn.Context, plan turn.ExecutionPlan, names []string) []map[string]any {
	if len(names) == 0 {
		return allSpecs(c, plan)
	}
	index := specIndex(c, plan)
	out := make([]map[string]any, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if _, ok := seen[name]; ok {
			continue
		}
		if spec, ok := index[name]; ok {
			out = append(out, spec)
			seen[name] = struct{}{}
		}
	}
	return out
}

// AllSpecs returns every tool schema (registry listing, tests).
func AllSpecs(c turn.Context, plan turn.ExecutionPlan) []map[string]any {
	return allSpecs(c, plan)
}

func allSpecs(c turn.Context, plan turn.ExecutionPlan) []map[string]any {
	specs := make([]map[string]any, 0, 16)
	specs = append(specs, observabilitySpecs()...)
	specs = append(specs, discoverySpecs()...)
	specs = append(specs, knowledgeSpecs(plan.AllowWeb)...)
	if c.Scoped() {
		specs = append(specs, scopeSpecs()...)
	}
	return specs
}

func specIndex(c turn.Context, plan turn.ExecutionPlan) map[string]map[string]any {
	index := make(map[string]map[string]any)
	for _, spec := range allSpecs(c, plan) {
		if name, ok := specName(spec); ok {
			index[name] = spec
		}
	}
	return index
}

func specName(spec map[string]any) (string, bool) {
	fn, ok := spec["function"].(map[string]any)
	if !ok {
		return "", false
	}
	name, _ := fn["name"].(string)
	return name, name != ""
}

func toolSpec(name, description string, parameters map[string]any) map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        name,
			"description": description,
			"parameters":  parameters,
		},
	}
}
