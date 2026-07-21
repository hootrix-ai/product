package catalog

// Kind distinguishes skill vs plugin catalog resolution.
type Kind string

const (
	KindSkill  Kind = "skill"
	KindPlugin Kind = "plugin"
)

// Source indicates how a recommendation was resolved.
type Source string

const (
	SourceClawHub    Source = "clawhub"
	SourceClawHubLLM Source = "clawhub+llm"
	SourceFallback   Source = "fallback"
)

// Candidate is a ClawHub search hit before final selection.
type Candidate struct {
	Slug        string  `json:"slug,omitempty"`
	Owner       string  `json:"owner,omitempty"`
	Name        string  `json:"name,omitempty"`
	DisplayName string  `json:"display_name,omitempty"`
	Summary     string  `json:"summary,omitempty"`
	Score       float64 `json:"score,omitempty"`
}

// ResolveResult is the output of skill or plugin resolution.
type ResolveResult struct {
	Kind        Kind
	Source      Source
	Slug        string
	Owner       string
	Name        string
	Title       string
	Rationale   string
	Install     string
	Confidence  float64
}

// OK reports whether the result is strong enough to recommend.
func (r *ResolveResult) OK(minConfidence float64) bool {
	if r == nil || r.Install == "" {
		return false
	}
	return r.Confidence >= minConfidence
}

// Hints carries pre-resolved catalog recommendations for a trace.
type Hints struct {
	Skill  *ResolveResult
	Plugin *ResolveResult
}

// ResolveInput is shared input for skill/plugin resolution.
type ResolveInput struct {
	TraceText string
	Platform  string
	SkillHist map[string]int
	Installed map[string]bool
}
