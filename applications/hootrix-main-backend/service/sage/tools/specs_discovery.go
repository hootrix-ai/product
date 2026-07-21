package tools

func discoverySpecs() []map[string]any {
	return []map[string]any{
		toolSpec(NameSearchSkills, "Search OpenClaw skills on ClawHub (vector index + live API). BEFORE calling: analyze the user's question and set query to specific capability keywords (e.g. send email, weather). Returns context_block for you to filter — not for direct user display.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "LLM-derived capability keywords for RAG search (2–6 terms). Example: send email smtp — never skill/plugin/catalog alone"},
				"limit": map[string]any{"type": "integer", "description": "Max rows (default 10)"},
			},
			"required": []string{"query"},
		}),
		toolSpec(NameSearchPlugins, "Search OpenClaw plugins on ClawHub (vector index + live API). BEFORE calling: analyze the user's question and set query to specific integration/channel keywords. Returns context_block for LLM filtering.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string", "description": "LLM-derived keywords for RAG search (2–6 terms). Example: whatsapp channel — never plugin/catalog alone"},
				"limit": map[string]any{"type": "integer", "description": "Max rows (default 10)"},
			},
			"required": []string{"query"},
		}),
	}
}
