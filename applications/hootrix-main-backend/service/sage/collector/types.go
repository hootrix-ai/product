package collector

// FeatureBundle is the internal analysis read API response.
type FeatureBundle struct {
	Scope struct {
		TraceID   string `json:"trace_id,omitempty"`
		ThreadKey string `json:"thread_key,omitempty"`
		AgentID   string `json:"agent_id,omitempty"`
		SinceMs   *int64 `json:"since_ms,omitempty"`
		UntilMs   *int64 `json:"until_ms,omitempty"`
	} `json:"scope"`
	Traces []TraceRow `json:"traces"`
	Spans  []SpanRow  `json:"spans"`
	AuditSummary struct {
		ErrorEvents int      `json:"error_events"`
		LoopAlerts  int      `json:"loop_alerts"`
		TopRiskFlags []string `json:"top_risk_flags"`
	} `json:"audit_summary"`
	Aggregates struct {
		TokensByModel     map[string]int64 `json:"tokens_by_model"`
		ToolCallHist      map[string]int   `json:"tool_call_hist"`
		SkillCallHist     map[string]int   `json:"skill_call_hist"`
		SemanticKindHist  map[string]int   `json:"semantic_kind_hist"`
	} `json:"aggregates"`
}

type TraceRow struct {
	TraceID     string   `json:"trace_id"`
	ThreadID    string   `json:"thread_id,omitempty"`
	TotalTokens int64    `json:"total_tokens"`
	TotalCost   float64  `json:"total_cost"`
	DurationMs  int64    `json:"duration_ms"`
	ErrorInfo   string   `json:"error_info,omitempty"`
	Model       string   `json:"model,omitempty"`
	MetadataJSON string  `json:"metadata_json,omitempty"`
}

type SpanRow struct {
	SpanID           string `json:"span_id"`
	TraceID          string `json:"trace_id"`
	ParentSpanID     string `json:"parent_span_id,omitempty"`
	SemanticKind     string `json:"semantic_kind,omitempty"`
	Name             string `json:"name"`
	Model            string `json:"model,omitempty"`
	Tokens           int64  `json:"tokens"`
	PromptTokens     int64  `json:"prompt_tokens,omitempty"`
	CompletionTokens int64  `json:"completion_tokens,omitempty"`
	DurationMs       int64  `json:"duration_ms"`
	Error            string `json:"error,omitempty"`
	InputSummary     string `json:"input_summary,omitempty"`
	OutputSummary    string `json:"output_summary,omitempty"`
}

type TopTracesResponse struct {
	Rows []TraceRow `json:"rows"`
}

type BehaviorDeltaResponse struct {
	Current  map[string]int `json:"current"`
	Previous map[string]int `json:"previous"`
	Delta    map[string]int `json:"delta"`
}

type DailyCostResponse struct {
	TokensByDay []DayTokens `json:"tokens_by_day"`
	TotalTokens int64       `json:"total_tokens"`
}

type DayTokens struct {
	Day    string `json:"day"`
	Tokens int64  `json:"tokens"`
}

type ResolveSpanResponse struct {
	SpanID       string `json:"span_id"`
	TraceID      string `json:"trace_id"`
	ThreadID     string `json:"thread_id,omitempty"`
	Name         string `json:"name"`
	SemanticKind string `json:"semantic_kind,omitempty"`
	Tokens       int64  `json:"tokens"`
	PromptTokens int64  `json:"prompt_tokens,omitempty"`
	CompletionTokens int64 `json:"completion_tokens,omitempty"`
	DurationMs   int64  `json:"duration_ms,omitempty"`
	Model        string `json:"model,omitempty"`
	Error        string `json:"error,omitempty"`
	InputSummary string `json:"input_summary,omitempty"`
	OutputSummary string `json:"output_summary,omitempty"`
}
