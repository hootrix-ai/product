package tools

func knowledgeSpecs(allowWeb bool) []map[string]any {
	specs := []map[string]any{
		toolSpec(NameSearchKnowledge, "Vector search OpenClaw docs and ClawHub knowledge. BEFORE calling: analyze the user's question and set query to specific topic keywords. Returns context_block for you to filter — not for direct user display.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":   map[string]any{"type": "string", "description": "LLM-derived topic keywords for RAG search (2–6 terms), not generic words like docs/knowledge alone"},
				"sources": map[string]any{"type": "string", "enum": []string{"all", "docs", "skills", "plugins"}, "description": "Source filter (default all)"},
				"limit":   map[string]any{"type": "integer", "description": "Max results (default 5)"},
			},
			"required": []string{"query"},
		}),
	}
	if allowWeb {
		specs = append(specs, toolSpec(NameFetchURL, "Fetch a public http(s) web page and return extracted plain text. Use when the user shares a documentation or blog URL.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url":   map[string]any{"type": "string", "description": "Public http(s) URL to fetch"},
				"focus": map[string]any{"type": "string", "description": "Optional hint about what to extract or summarize from the page"},
			},
			"required": []string{"url"},
		}))
	}
	return specs
}
