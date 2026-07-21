-- =============================================================================
-- 004: 删除 Sage 旧名兼容 VIEW（物理表已为 sage_*，Go 代码不再引用旧名）
-- =============================================================================

DO $$
DECLARE
    v TEXT;
BEGIN
    FOREACH v IN ARRAY ARRAY[
        'trace_analysis_jobs',
        'trace_analysis_results',
        'recommendations',
        'analyst_conversations',
        'analyst_messages',
        'comparison_experiments',
        'analyst_effectiveness_events',
        'analyst_messages_archive'
    ]
    LOOP
        IF EXISTS (
            SELECT 1
            FROM pg_class c
            JOIN pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'public'
              AND c.relname = v
              AND c.relkind = 'v'
        ) THEN
            EXECUTE format('DROP VIEW %I', v);
        END IF;
    END LOOP;
END $$;
