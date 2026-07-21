-- =============================================================================
-- 002: 删除 site_account_tokens.pending_email（换绑邮箱已下线）
-- =============================================================================

ALTER TABLE site_account_tokens DROP COLUMN IF EXISTS pending_email;
