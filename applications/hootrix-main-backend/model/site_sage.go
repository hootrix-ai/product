package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Sage agent persistence — physical tables use sage_* prefix (see data/migrations/000_sage_rename_views.sql).

// Sage table names (physical PostgreSQL tables).
const (
	TableSageAnalysisJobs          = "sage_analysis_jobs"
	TableSageAnalysisResults       = "sage_analysis_results"
	TableSageRecommendations       = "sage_recommendations"
	TableSageConversations         = "sage_conversations"
	TableSageMessages              = "sage_messages"
	TableSageComparisonExperiments = "sage_comparison_experiments"
	TableSageEffectivenessEvents   = "sage_effectiveness_events"
	TableSageMessagesArchive       = "sage_messages_archive"
)

const (
	SageJobStatusQueued    = "queued"
	SageJobStatusRunning   = "running"
	SageJobStatusSucceeded = "succeeded"
	SageJobStatusFailed    = "failed"
	SageJobStatusDegraded  = "degraded"
	SageJobStatusCancelled = "cancelled"

	SageExpStatusCreating     = "creating"
	SageExpStatusShadowReady  = "shadow_ready"
	SageExpStatusAwaitingLive = "awaiting_live"
	SageExpStatusCompleted    = "completed"
	SageExpStatusFailed       = "failed"

	SageRecFeedbackAccepted = "accepted"
	SageRecFeedbackRejected = "rejected"
)

// SageAnalysisJob deep analysis job triggered from Sage chat or API.
type SageAnalysisJob struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID       string     `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	WorkspaceID    uint64     `gorm:"column:workspace_id;index;index:idx_trace_analysis_jobs_ws_status_created,priority:1;not null"`
	TriggerUserID  uint64     `gorm:"column:trigger_user_id;index;not null"`
	TargetType     string     `gorm:"column:target_type;size:32;not null"`
	TargetRef      string     `gorm:"column:target_ref;size:512;not null"`
	TimeWindowJSON string     `gorm:"column:time_window_json;type:text"`
	Status         string     `gorm:"column:status;size:32;index;index:idx_trace_analysis_jobs_ws_status_created,priority:2;not null;default:queued"`
	IdempotencyKey string     `gorm:"column:idempotency_key;size:128;uniqueIndex"`
	AnalysisModel  string     `gorm:"column:analysis_model;size:128"`
	TokenUsage     int        `gorm:"column:token_usage;not null;default:0"`
	ErrorMessage   string     `gorm:"column:error_message;type:text"`
	CreditsCharged float64    `gorm:"column:credits_charged;type:decimal(18,4);not null;default:0"`
	CreatedAt      time.Time  `gorm:"column:created_at;index:idx_trace_analysis_jobs_ws_status_created,priority:3"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
	FinishedAt     *time.Time `gorm:"column:finished_at"`
}

func (*SageAnalysisJob) TableName() string { return TableSageAnalysisJobs }

func (j *SageAnalysisJob) BeforeCreate(tx *gorm.DB) error {
	if j.PublicID == "" {
		j.PublicID = uuid.New().String()
	}
	if j.Status == "" {
		j.Status = SageJobStatusQueued
	}
	return nil
}

// SageAnalysisResult structured pipeline output for a job.
type SageAnalysisResult struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	JobID           uint64    `gorm:"column:job_id;uniqueIndex;not null"`
	FeatureSnapshot string    `gorm:"column:feature_snapshot;type:jsonb"`
	RawLLMOutput    string    `gorm:"column:raw_llm_output;type:jsonb"`
	ValidatedOutput string    `gorm:"column:validated_output;type:jsonb"`
	SchemaVersion   string    `gorm:"column:schema_version;size:32;not null;default:v1"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

func (*SageAnalysisResult) TableName() string { return TableSageAnalysisResults }

func (r *SageAnalysisResult) BeforeCreate(tx *gorm.DB) error {
	r.FeatureSnapshot = NormalizeJSONB(r.FeatureSnapshot)
	r.RawLLMOutput = NormalizeJSONB(r.RawLLMOutput)
	r.ValidatedOutput = NormalizeJSONB(r.ValidatedOutput)
	return nil
}

// SageRecommendation optimization recommendation from Sage analysis.
type SageRecommendation struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement"`
	PublicID           string    `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	JobID              uint64    `gorm:"column:job_id;index;not null"`
	Type               string    `gorm:"column:type;size:64;not null"`
	Pillar             string    `gorm:"column:pillar;size:32;index;not null"`
	Category           string    `gorm:"column:category;size:32"`
	Title              string    `gorm:"column:title;size:512;not null"`
	Body               string    `gorm:"column:body;type:text"`
	EvidenceRefsJSON   string    `gorm:"column:evidence_refs;type:jsonb"`
	MetricsBeforeJSON  string    `gorm:"column:metrics_before;type:jsonb"`
	MetricsAfterJSON   string    `gorm:"column:estimated_metrics_after;type:jsonb"`
	Confidence         float64   `gorm:"column:confidence;type:decimal(5,4);not null;default:0"`
	UserFeedback       string    `gorm:"column:user_feedback;size:32"`
	UserFeedbackNote   string    `gorm:"column:user_feedback_note;type:text"`
	ActionsJSON        string    `gorm:"column:actions;type:jsonb"`
	ActionDraftJSON    string    `gorm:"column:action_draft;type:jsonb"`
	VerificationStatus string    `gorm:"column:verification_status;size:32"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (*SageRecommendation) TableName() string { return TableSageRecommendations }

func (r *SageRecommendation) BeforeCreate(tx *gorm.DB) error {
	if r.PublicID == "" {
		r.PublicID = uuid.New().String()
	}
	r.EvidenceRefsJSON = NormalizeJSONB(r.EvidenceRefsJSON)
	r.MetricsBeforeJSON = NormalizeJSONB(r.MetricsBeforeJSON)
	r.MetricsAfterJSON = NormalizeJSONB(r.MetricsAfterJSON)
	r.ActionsJSON = NormalizeJSONB(r.ActionsJSON)
	r.ActionDraftJSON = NormalizeJSONB(r.ActionDraftJSON)
	return nil
}

// SageConversation chat session with Sage.
type SageConversation struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	PublicID    string    `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	WorkspaceID uint64    `gorm:"column:workspace_id;index;index:idx_analyst_conversations_ws_user_updated,priority:1;not null"`
	UserID      uint64    `gorm:"column:user_id;index;index:idx_analyst_conversations_ws_user_updated,priority:2;not null"`
	Title       string    `gorm:"column:title;size:512"`
	ContextJSON string    `gorm:"column:context;type:jsonb"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;index:idx_analyst_conversations_ws_user_updated,priority:3"`
}

func (*SageConversation) TableName() string { return TableSageConversations }

func (c *SageConversation) BeforeCreate(tx *gorm.DB) error {
	if c.PublicID == "" {
		c.PublicID = uuid.New().String()
	}
	return nil
}

// SageMessage single message in a Sage conversation.
type SageMessage struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	PublicID        string    `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	ConversationID  uint64    `gorm:"column:conversation_id;index;index:idx_analyst_messages_conv_created,priority:1;not null"`
	Role            string    `gorm:"column:role;size:32;not null"`
	Content         string    `gorm:"column:content;type:text"`
	ToolCallsJSON   string    `gorm:"column:tool_calls;type:jsonb"`
	JobID           *uint64   `gorm:"column:job_id"`
	StreamingStatus string    `gorm:"column:streaming_status;size:32"`
	CreatedAt       time.Time `gorm:"column:created_at;index:idx_analyst_messages_conv_created,priority:2"`
	ExpiresAt       *time.Time `gorm:"column:expires_at;index"`
}

func (*SageMessage) TableName() string { return TableSageMessages }

func (m *SageMessage) BeforeCreate(tx *gorm.DB) error {
	if m.PublicID == "" {
		m.PublicID = uuid.New().String()
	}
	m.ToolCallsJSON = NormalizeJSONB(m.ToolCallsJSON)
	return nil
}

// SageComparisonExperiment baseline vs shadow vs live comparison.
type SageComparisonExperiment struct {
	ID                    uint64     `gorm:"primaryKey;autoIncrement"`
	PublicID              string     `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	WorkspaceID           uint64     `gorm:"column:workspace_id;index;not null"`
	UserID                uint64     `gorm:"column:user_id;index;not null"`
	RecommendationID      uint64     `gorm:"column:recommendation_id;index;not null"`
	AnalysisJobID         *uint64    `gorm:"column:analysis_job_id;index"`
	BaselineTraceID       string     `gorm:"column:baseline_trace_id;size:128;not null"`
	BaselineThreadKey     string     `gorm:"column:baseline_thread_key;size:512"`
	BaselineMetricsJSON   string     `gorm:"column:baseline_metrics;type:jsonb"`
	ShadowMetricsJSON     string     `gorm:"column:shadow_metrics;type:jsonb"`
	LiveTraceID           string     `gorm:"column:live_trace_id;size:128"`
	LiveMetricsJSON       string     `gorm:"column:live_metrics;type:jsonb"`
	ReportJSON            string     `gorm:"column:report;type:jsonb"`
	ExperimentTag         string     `gorm:"column:experiment_tag;size:256;not null"`
	ApplyInstructionsJSON string     `gorm:"column:apply_instructions;type:jsonb"`
	Status                string     `gorm:"column:status;size:32;index;not null;default:creating"`
	IdempotencyKey        string     `gorm:"column:idempotency_key;size:128;uniqueIndex"`
	CreatedAt             time.Time  `gorm:"column:created_at"`
	UpdatedAt             time.Time  `gorm:"column:updated_at"`
	CompletedAt           *time.Time `gorm:"column:completed_at"`
}

func (*SageComparisonExperiment) TableName() string { return TableSageComparisonExperiments }

func (e *SageComparisonExperiment) BeforeCreate(tx *gorm.DB) error {
	if e.PublicID == "" {
		e.PublicID = uuid.New().String()
	}
	if e.Status == "" {
		e.Status = SageExpStatusCreating
	}
	if strings.TrimSpace(e.ExperimentTag) == "" {
		e.ExperimentTag = "hootrix.experiment_id=" + e.PublicID
	}
	e.BaselineMetricsJSON = NormalizeJSONB(e.BaselineMetricsJSON)
	e.ShadowMetricsJSON = NormalizeJSONB(e.ShadowMetricsJSON)
	e.LiveMetricsJSON = NormalizeJSONB(e.LiveMetricsJSON)
	e.ReportJSON = NormalizeJSONB(e.ReportJSON)
	e.ApplyInstructionsJSON = NormalizeJSONB(e.ApplyInstructionsJSON)
	return nil
}

// SageEffectivenessEvent product KPI events for Sage quality tracking.
type SageEffectivenessEvent struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement"`
	WorkspaceID  uint64    `gorm:"column:workspace_id;index;not null"`
	UserID       uint64    `gorm:"column:user_id;index;not null"`
	EventType    string    `gorm:"column:event_type;size:64;index;not null"`
	JobID        *uint64   `gorm:"column:job_id"`
	RecID        *uint64   `gorm:"column:recommendation_id"`
	ExpID        *uint64   `gorm:"column:experiment_id"`
	MetadataJSON string    `gorm:"column:metadata;type:jsonb"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (*SageEffectivenessEvent) TableName() string { return TableSageEffectivenessEvents }

func (e *SageEffectivenessEvent) BeforeCreate(tx *gorm.DB) error {
	e.MetadataJSON = NormalizeJSONB(e.MetadataJSON)
	return nil
}

// SagePlaybookCase stores Live-verified optimization patterns for case-based retrieval.
type SagePlaybookCase struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement"`
	PublicID           string    `gorm:"column:public_id;type:uuid;uniqueIndex;not null"`
	WorkspaceID        uint64    `gorm:"column:workspace_id;index;not null"`
	RuleID             string    `gorm:"column:rule_id;size:64;index;not null"`
	Pillar             string    `gorm:"column:pillar;size:32;index"`
	Platform           string    `gorm:"column:platform;size:32"`
	FingerprintKey     string    `gorm:"column:fingerprint_key;size:512;index;not null"`
	FingerprintJSON    string    `gorm:"column:fingerprint_json;type:jsonb"`
	ReportSnapshotJSON string    `gorm:"column:report_snapshot_json;type:jsonb"`
	LiveDeltaJSON      string    `gorm:"column:live_delta_json;type:jsonb"`
	SuccessCount       int       `gorm:"column:success_count;not null;default:1"`
	RecommendationID   *uint64   `gorm:"column:recommendation_id"`
	ExperimentID       *uint64   `gorm:"column:experiment_id"`
	CreatedAt          time.Time `gorm:"column:created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"`
}

func (*SagePlaybookCase) TableName() string { return "sage_playbook_cases" }

func (c *SagePlaybookCase) BeforeCreate(tx *gorm.DB) error {
	if c.PublicID == "" {
		c.PublicID = uuid.New().String()
	}
	c.FingerprintJSON = NormalizeJSONB(c.FingerprintJSON)
	c.ReportSnapshotJSON = NormalizeJSONB(c.ReportSnapshotJSON)
	c.LiveDeltaJSON = NormalizeJSONB(c.LiveDeltaJSON)
	return nil
}
