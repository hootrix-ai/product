-- =============================================================================
-- Hootrix 主站 · Sage 智能分析表 DDL（PostgreSQL）
-- =============================================================================
-- 物理表使用 sage_* 前缀。旧名兼容 VIEW 见 data/migrations/000_sage_rename_views.sql
-- =============================================================================

SET client_encoding = 'UTF8';

CREATE TABLE IF NOT EXISTS sage_analysis_jobs (
    id               BIGSERIAL PRIMARY KEY,
    public_id        UUID NOT NULL,
    workspace_id     BIGINT NOT NULL,
    trigger_user_id  BIGINT NOT NULL,
    target_type      VARCHAR(32) NOT NULL,
    target_ref       VARCHAR(512) NOT NULL,
    time_window_json TEXT,
    status           VARCHAR(32) NOT NULL DEFAULT 'queued',
    idempotency_key  VARCHAR(128),
    analysis_model   VARCHAR(128),
    token_usage      INT NOT NULL DEFAULT 0,
    error_message    TEXT,
    credits_charged  DECIMAL(18, 4) NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ,
    updated_at       TIMESTAMPTZ,
    finished_at      TIMESTAMPTZ
);

COMMENT ON TABLE sage_analysis_jobs IS 'Sage 深度分析任务';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_analysis_jobs_public_id ON sage_analysis_jobs (public_id);
CREATE INDEX IF NOT EXISTS idx_sage_analysis_jobs_workspace_id ON sage_analysis_jobs (workspace_id);
CREATE INDEX IF NOT EXISTS idx_sage_analysis_jobs_ws_status_created ON sage_analysis_jobs (workspace_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS sage_analysis_results (
    id               BIGSERIAL PRIMARY KEY,
    job_id           BIGINT NOT NULL,
    feature_snapshot JSONB,
    raw_llm_output   JSONB,
    validated_output JSONB,
    schema_version   VARCHAR(32) NOT NULL DEFAULT 'v1',
    created_at       TIMESTAMPTZ
);

COMMENT ON TABLE sage_analysis_results IS 'Sage 分析任务结构化输出';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_analysis_results_job_id ON sage_analysis_results (job_id);

CREATE TABLE IF NOT EXISTS sage_recommendations (
    id                      BIGSERIAL PRIMARY KEY,
    public_id               UUID NOT NULL,
    job_id                  BIGINT NOT NULL,
    type                    VARCHAR(64) NOT NULL,
    pillar                  VARCHAR(32) NOT NULL,
    category                VARCHAR(32),
    title                   VARCHAR(512) NOT NULL,
    body                    TEXT,
    evidence_refs           JSONB,
    metrics_before          JSONB,
    estimated_metrics_after JSONB,
    confidence              DECIMAL(5, 4) NOT NULL DEFAULT 0,
    user_feedback           VARCHAR(32),
    user_feedback_note      TEXT,
    actions                 JSONB,
    action_draft            JSONB,
    verification_status     VARCHAR(32),
    created_at              TIMESTAMPTZ,
    updated_at              TIMESTAMPTZ
);

COMMENT ON TABLE sage_recommendations IS 'Sage 优化建议';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_recommendations_public_id ON sage_recommendations (public_id);
CREATE INDEX IF NOT EXISTS idx_sage_recommendations_job_id ON sage_recommendations (job_id);

CREATE TABLE IF NOT EXISTS sage_conversations (
    id           BIGSERIAL PRIMARY KEY,
    public_id    UUID NOT NULL,
    workspace_id BIGINT NOT NULL,
    user_id      BIGINT NOT NULL,
    title        VARCHAR(512),
    context      JSONB,
    created_at   TIMESTAMPTZ,
    updated_at   TIMESTAMPTZ
);

COMMENT ON TABLE sage_conversations IS 'Sage 对话会话';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_conversations_public_id ON sage_conversations (public_id);
CREATE INDEX IF NOT EXISTS idx_sage_conversations_ws_user_updated ON sage_conversations (workspace_id, user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS sage_messages (
    id               BIGSERIAL PRIMARY KEY,
    public_id        UUID NOT NULL,
    conversation_id  BIGINT NOT NULL,
    role             VARCHAR(32) NOT NULL,
    content          TEXT,
    tool_calls       JSONB,
    job_id           BIGINT,
    streaming_status VARCHAR(32),
    created_at       TIMESTAMPTZ
);

COMMENT ON TABLE sage_messages IS 'Sage 对话消息';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_messages_public_id ON sage_messages (public_id);
CREATE INDEX IF NOT EXISTS idx_sage_messages_conv_created ON sage_messages (conversation_id, created_at);

CREATE TABLE IF NOT EXISTS sage_comparison_experiments (
    id                  BIGSERIAL PRIMARY KEY,
    public_id           UUID NOT NULL,
    workspace_id        BIGINT NOT NULL,
    user_id             BIGINT NOT NULL,
    recommendation_id   BIGINT NOT NULL,
    analysis_job_id     BIGINT,
    baseline_trace_id   VARCHAR(128) NOT NULL,
    baseline_thread_key VARCHAR(512),
    baseline_metrics    JSONB,
    shadow_metrics      JSONB,
    live_trace_id       VARCHAR(128),
    live_metrics        JSONB,
    report              JSONB,
    experiment_tag      VARCHAR(256) NOT NULL,
    apply_instructions  JSONB,
    status              VARCHAR(32) NOT NULL DEFAULT 'creating',
    idempotency_key     VARCHAR(128),
    created_at          TIMESTAMPTZ,
    updated_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ
);

COMMENT ON TABLE sage_comparison_experiments IS 'Sage 对比实验';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_comparison_experiments_public_id ON sage_comparison_experiments (public_id);

CREATE TABLE IF NOT EXISTS sage_effectiveness_events (
    id                BIGSERIAL PRIMARY KEY,
    workspace_id      BIGINT NOT NULL,
    user_id           BIGINT NOT NULL,
    event_type        VARCHAR(64) NOT NULL,
    job_id            BIGINT,
    recommendation_id BIGINT,
    experiment_id     BIGINT,
    metadata          JSONB,
    created_at        TIMESTAMPTZ
);

COMMENT ON TABLE sage_effectiveness_events IS 'Sage 效果追踪事件';

CREATE TABLE IF NOT EXISTS sage_playbook_cases (
    id                   BIGSERIAL PRIMARY KEY,
    public_id            UUID NOT NULL,
    workspace_id         BIGINT NOT NULL,
    rule_id              VARCHAR(64) NOT NULL,
    pillar               VARCHAR(32),
    platform             VARCHAR(32),
    fingerprint_key      VARCHAR(512) NOT NULL,
    fingerprint_json     JSONB,
    report_snapshot_json JSONB,
    live_delta_json      JSONB,
    success_count        INT NOT NULL DEFAULT 1,
    recommendation_id    BIGINT,
    experiment_id        BIGINT,
    created_at           TIMESTAMPTZ,
    updated_at           TIMESTAMPTZ
);

COMMENT ON TABLE sage_playbook_cases IS 'Sage Live 验证案例库';

CREATE UNIQUE INDEX IF NOT EXISTS ux_sage_playbook_cases_public_id ON sage_playbook_cases (public_id);
