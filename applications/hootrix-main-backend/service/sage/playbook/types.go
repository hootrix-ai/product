package playbook

import "hootrix-main-backend/service/sage/rules"

const SchemaVersion = "v2"

// AgentOptimizationReport is the user-facing three-part optimization report.
type AgentOptimizationReport struct {
	SchemaVersion   string               `json:"schema_version"`
	RuleID          string               `json:"rule_id"`
	Pillar          string               `json:"pillar"`
	Confidence      float64              `json:"confidence"`
	AnalysisScope   string               `json:"analysis_scope,omitempty"` // trace | thread | agent
	Problem         ProblemStatement     `json:"problem"`
	Strategy        OptimizationStrategy `json:"strategy"`
	Steps           []OptimizationStep   `json:"steps"`
	Source          string               `json:"source,omitempty"` // template | registry | llm_enriched | business
	BusinessPattern string               `json:"business_pattern,omitempty"`
}

// ProblemStatement answers: what is wrong with the agent?
type ProblemStatement struct {
	Headline        string              `json:"headline"`
	Symptoms        []string            `json:"symptoms"`
	RootCause       string              `json:"root_cause"`
	Severity        string              `json:"severity"` // low|medium|high|critical
	EvidenceRefs    []rules.EvidenceRef `json:"evidence_refs"`
	EvidenceSummary string              `json:"evidence_summary"`
	TechnicalDetail string              `json:"technical_detail,omitempty"`
}

// OptimizationStrategy answers: how should the user optimize?
type OptimizationStrategy struct {
	Summary      string   `json:"summary"`
	Directions   []string `json:"directions"`
	Rationale    string   `json:"rationale"`
	Tradeoffs    []string `json:"tradeoffs,omitempty"`
	PrimaryLever string   `json:"primary_lever,omitempty"` // prompt | config | skill | workflow | security
}

// OptimizationStep answers: what are the concrete operations?
type OptimizationStep struct {
	StepID        string        `json:"step_id"`
	Order         int           `json:"order"`
	Title         string        `json:"title"`
	Description   string        `json:"description"`
	Operation     OperationSpec `json:"operation"`
	ExpectedDelta StepEffect    `json:"expected_delta,omitempty"`
	RiskTier      string        `json:"risk_tier"`
	ActionLabel   string        `json:"action_label"`
	ActionID      string        `json:"action_id"`
	Lever         string        `json:"lever,omitempty"` // prompt | config | skill | workflow | security
}

// OperationSpec describes a copy-paste or navigate operation.
type OperationSpec struct {
	Kind           string         `json:"kind"`
	Target         string         `json:"target"`
	TargetFile     string         `json:"target_file,omitempty"`
	Before         string         `json:"before,omitempty"`
	After          string         `json:"after,omitempty"`
	CopyPayload    string         `json:"copy_payload,omitempty"`
	NavigateRoute  string         `json:"navigate_route,omitempty"`
	NavigateParams map[string]any `json:"navigate_params,omitempty"`
}

// StepEffect per-step expected metric change.
type StepEffect struct {
	Explanation string `json:"explanation"`
}

// EvidencePack trace-specific evidence for template filling.
type EvidencePack struct {
	Platform                 string
	TraceID                  string
	AgentID                  string
	ThinkingLevel            string
	CostUSD                  float64
	TopRepeatedTool          string
	TopRepeatedCount         int
	TopSkill                 string
	TopSkillCount            int
	RecommendedSkillSlug     string
	RecommendedSkillTitle    string
	RecommendedSkillInstall  string
	RecommendedSkillSource   string
	RecommendedPluginName    string
	RecommendedPluginTitle   string
	RecommendedPluginInstall string
	RecommendedPluginSource  string
	BloatSpanName            string
	BloatSpanKind            string
	BloatSpanTokens          int64
	BloatSpanSharePct        float64
	LoopAlerts               int
	SecurityFlags            []string
	SensitivePaths           []string
	FailedError              string
	FailedSpanID             string
	TraceUserText            string
	BusinessPattern          string // matched business_playbooks.yaml id
}

// AgentPromptPath returns the OpenClaw agent prompt file path.
func (ev EvidencePack) AgentPromptPath() string {
	return agentPromptPath(ev.AgentID)
}
