package tools

func scopeSpecs() []map[string]any {
	return []map[string]any{
		toolSpec(NameScan, "Query CACHED trace/span JSON via jq path (after get_trace_card or read_span). NOT for ClawHub catalog search — use search_skills/search_plugins for that.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"type": map[string]any{
					"type":        "string",
					"enum":        []string{"trace", "thread", "span"},
					"description": "Entity type",
				},
				"id": map[string]any{
					"type":        "string",
					"description": "Trace id, thread key, or span id",
				},
				"expression": map[string]any{
					"type":        "string",
					"description": "Path e.g. .trace_card.top_cost_spans[], .spans[0].name, ..|select(.error?)",
				},
			},
			"required": []string{"type", "id", "expression"},
		}),
		toolSpec(NameSearch, "Keyword search over CACHED trace/span strings; returns jq paths for scan. Requires get_trace_card or read_span first. NOT search_skills or search_knowledge.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"type": map[string]any{
					"type":        "string",
					"enum":        []string{"trace", "thread", "span"},
					"description": "Entity type (defaults to current scope)",
				},
				"id": map[string]any{
					"type":        "string",
					"description": "Trace id, thread key, or span id (defaults to current scope)",
				},
				"pattern": map[string]any{
					"type":        "string",
					"description": "Keyword to find (literal, case-insensitive); use /regex/ for regex",
				},
				"path": map[string]any{
					"type":        "string",
					"description": "Optional narrow scope e.g. .spans[]",
				},
			},
			"required": []string{"pattern"},
		}),
		toolSpec(NameTraceCard, "Compact cost/error summary for the scoped trace or thread. Call before scan/search to populate cache. NOT for workspace-wide top traces (use get_top_traces).", map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
		toolSpec(NameDeepAnalysis, "Run full rules+LLM analysis job on scoped trace/thread; returns recommendations.", map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}),
	}
}
