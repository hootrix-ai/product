package tools

func observabilitySpecs() []map[string]any {
	return []map[string]any{
		toolSpec(NameTopTraces, "List highest token or cost traces in the workspace.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sort":  map[string]any{"type": "string", "enum": []string{"tokens", "cost"}, "description": "Sort key"},
				"limit": map[string]any{"type": "integer", "description": "Max rows (default 10)"},
			},
		}),
		toolSpec(NameDailyCost, "Daily token spend over a recent window.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"days": map[string]any{"type": "integer", "description": "Lookback days (default 7)"},
			},
		}),
		toolSpec(NameBehaviorDelta, "Compare tool-call histograms: current window vs previous window.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"days": map[string]any{"type": "integer", "description": "Window length in days (default 7)"},
			},
		}),
		toolSpec(NameFindTracesByMetadata, "Find traces whose metadata contains a key/value pair.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"metadata_key":   map[string]any{"type": "string", "description": "Metadata field name"},
				"metadata_value": map[string]any{"type": "string", "description": "Metadata field value"},
				"limit":          map[string]any{"type": "integer", "description": "Max rows (default 10)"},
			},
			"required": []string{"metadata_key", "metadata_value"},
		}),
		toolSpec(NameErrorSummary, "Aggregate failed traces/spans, top error messages, loop alerts, and risk flags. Use for failures, timeouts, exceptions — NOT for general slowness (use get_latency_stats). Scoped or workspace window.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"days": map[string]any{"type": "integer", "description": "Lookback days when unscoped (default 7)"},
			},
		}),
		toolSpec(NameLatencyStats, "P50/P95 span latency and slowest spans/tools. Use for slow/bottleneck/p95 questions — NOT for hard failures (use get_error_summary). Scoped or workspace window.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"days":  map[string]any{"type": "integer", "description": "Lookback days when unscoped (default 7)"},
				"limit": map[string]any{"type": "integer", "description": "Max slowest rows (default 10)"},
			},
		}),
		toolSpec(NameReadSpan, "Fetch expanded input/output for ONE span in the current trace/thread scope. Requires span_ref. For trace overview first use get_trace_card — NOT for ClawHub/skill search.", map[string]any{
			"type": "object",
			"properties": map[string]any{
				"span_ref": map[string]any{"type": "string", "description": "Span id, name, or id suffix"},
			},
			"required": []string{"span_ref"},
		}),
	}
}
