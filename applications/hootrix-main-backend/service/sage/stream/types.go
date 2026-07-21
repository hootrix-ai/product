package stream

import "encoding/json"

// AgentLoop telemetry persisted on Meta after AGENT_LOOP.
type AgentLoop struct {
	Rounds              int            `json:"rounds,omitempty"`
	ToolCalls           map[string]int `json:"tool_calls,omitempty"`
	DuplicateCalls      int            `json:"duplicate_calls,omitempty"`
	RejectedCalls       int            `json:"rejected_calls,omitempty"`
	RejectedCallsByName map[string]int `json:"rejected_calls_by_name,omitempty"`
	ToolCandidates      []string       `json:"tool_candidates,omitempty"`
	OverviewTruncated   bool           `json:"overview_truncated,omitempty"`
	ReadSpanEngaged   bool           `json:"read_span_engaged,omitempty"`
	ToolOutputChars   int            `json:"tool_output_chars,omitempty"`
	Goal              string         `json:"goal,omitempty"`
	Strategy          []PlanStep     `json:"strategy,omitempty"`
	PlanRevisions     int              `json:"plan_revisions,omitempty"`
	WorkingMemory     *WorkingMemory   `json:"working_memory,omitempty"`
	Evidence          *EvidenceSummary `json:"evidence,omitempty"`
	LoopMetrics       []LoopMetrics    `json:"loop_metrics,omitempty"`
}

// EvidenceSummary is the persisted Evidence Builder output.
type EvidenceSummary struct {
	Conclusion      string              `json:"conclusion,omitempty"`
	RootCause       string              `json:"rootCause,omitempty"`
	Evidence        []EvidenceItemEntry `json:"evidence,omitempty"`
	Confidence      float32             `json:"confidence,omitempty"`
	Recommendations []string            `json:"recommendations,omitempty"`
}

// EvidenceItemEntry is one evidence row in persisted synthesis output.
type EvidenceItemEntry struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// WorkingMemory is compressed agent findings persisted after AGENT_LOOP.
type WorkingMemory struct {
	RootCause       string   `json:"rootCause,omitempty"`
	SuspectServices []string `json:"suspectServices,omitempty"`
	Checked         []string `json:"checked,omitempty"`
	Findings        []string `json:"findings,omitempty"`
	OpenQuestions   []string `json:"openQuestions,omitempty"`
}

// PlanStep is a persisted strategy step from explicit agent planning.
type PlanStep struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status,omitempty"`
	ToolHint    string `json:"tool_hint,omitempty"`
}

// FollowUp is a composer chip (FOLLOWUPS phase).
type FollowUp struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Kind        string `json:"kind"`
	Message     string `json:"message,omitempty"`
	Intent      string `json:"intent,omitempty"`
	Href        string `json:"href,omitempty"`
	CopyContent string `json:"copy_content,omitempty"`
	Source      string `json:"source,omitempty"`
}

// Citation is a reference link (CITATIONS phase).
type Citation struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Snippet string `json:"snippet,omitempty"`
	Source  string `json:"source"`
	Brand   string `json:"brand"`
	Owner   string `json:"owner,omitempty"`
	Slug    string `json:"slug,omitempty"`
}

// SkillHit is a ClawHub skill recommendation on Meta.
type SkillHit struct {
	Title          string  `json:"title"`
	Owner          string  `json:"owner"`
	Slug           string  `json:"slug"`
	URL            string  `json:"url"`
	Summary        string  `json:"summary,omitempty"`
	Install        string  `json:"install"`
	Score          float64 `json:"score,omitempty"`
	Source         string  `json:"source,omitempty"`
	TraceProblem   string  `json:"trace_problem,omitempty"`
	Reason         string  `json:"reason,omitempty"`
	ExpectedEffect string  `json:"expected_effect,omitempty"`
}

// PluginHit is a ClawHub plugin recommendation on Meta.
type PluginHit struct {
	Name    string  `json:"name"`
	Owner   string  `json:"owner"`
	Slug    string  `json:"slug"`
	Title   string  `json:"title"`
	URL     string  `json:"url"`
	Summary string  `json:"summary,omitempty"`
	Install string  `json:"install"`
	Score   float64 `json:"score,omitempty"`
	Source  string  `json:"source,omitempty"`
}

// Recommendation is a deep-analysis job output item on Meta.
type Recommendation struct {
	PublicID   string          `json:"public_id"`
	Title      string          `json:"title"`
	Pillar     string          `json:"pillar"`
	Type       string          `json:"type"`
	Body       string          `json:"body"`
	Confidence float64         `json:"confidence"`
	Actions    string          `json:"actions"`
	Report     json.RawMessage `json:"report,omitempty"`
}
