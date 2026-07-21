-- =============================================================================
-- 000: Sage 物理表统一 rename 至 sage_*（须最先执行，在 GORM AutoMigrate 之前）
-- 旧名兼容 VIEW 已废弃，见 004_drop_sage_compat_views.sql
-- =============================================================================

DO $$
BEGIN
    IF to_regclass('public.trace_analysis_jobs') IS NOT NULL
       AND to_regclass('public.sage_analysis_jobs') IS NULL THEN
        ALTER TABLE trace_analysis_jobs RENAME TO sage_analysis_jobs;
    END IF;
    IF to_regclass('public.trace_analysis_results') IS NOT NULL
       AND to_regclass('public.sage_analysis_results') IS NULL THEN
        ALTER TABLE trace_analysis_results RENAME TO sage_analysis_results;
    END IF;
    IF to_regclass('public.recommendations') IS NOT NULL
       AND to_regclass('public.sage_recommendations') IS NULL THEN
        ALTER TABLE recommendations RENAME TO sage_recommendations;
    END IF;
    IF to_regclass('public.analyst_conversations') IS NOT NULL
       AND to_regclass('public.sage_conversations') IS NULL THEN
        ALTER TABLE analyst_conversations RENAME TO sage_conversations;
    END IF;
    IF to_regclass('public.analyst_messages') IS NOT NULL
       AND to_regclass('public.sage_messages') IS NULL THEN
        ALTER TABLE analyst_messages RENAME TO sage_messages;
    END IF;
    IF to_regclass('public.comparison_experiments') IS NOT NULL
       AND to_regclass('public.sage_comparison_experiments') IS NULL THEN
        ALTER TABLE comparison_experiments RENAME TO sage_comparison_experiments;
    END IF;
    IF to_regclass('public.analyst_effectiveness_events') IS NOT NULL
       AND to_regclass('public.sage_effectiveness_events') IS NULL THEN
        ALTER TABLE analyst_effectiveness_events RENAME TO sage_effectiveness_events;
    END IF;
END $$;

DO $$
BEGIN
    IF to_regclass('public.analyst_messages_archive') IS NOT NULL
       AND to_regclass('public.sage_messages_archive') IS NULL THEN
        ALTER TABLE analyst_messages_archive RENAME TO sage_messages_archive;
    END IF;
END $$;
