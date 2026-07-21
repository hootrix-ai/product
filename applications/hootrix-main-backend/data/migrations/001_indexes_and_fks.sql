-- =============================================================================
-- 001: 复合索引 + 外键（幂等，可重复执行）
-- =============================================================================

-- credit_ledger — FIFO 消费
CREATE INDEX IF NOT EXISTS idx_credit_ledger_consume
    ON credit_ledger (user_id, status, expires_at, granted_at);

-- analyst_conversations — 按 workspace + user 列表
CREATE INDEX IF NOT EXISTS idx_analyst_conversations_ws_user_updated
    ON sage_conversations (workspace_id, user_id, updated_at DESC);

-- analyst_messages — 拉取会话历史
CREATE INDEX IF NOT EXISTS idx_analyst_messages_conv_created
    ON sage_messages (conversation_id, created_at);

-- trace_analysis_jobs — 队列/列表
CREATE INDEX IF NOT EXISTS idx_trace_analysis_jobs_ws_status_created
    ON sage_analysis_jobs (workspace_id, status, created_at DESC);

-- site_account_tokens — 按用户清理过期 token
CREATE INDEX IF NOT EXISTS idx_site_account_tokens_user_kind_exp
    ON site_account_tokens (user_id, kind, expires_at);

-- ---------------------------------------------------------------------------
-- 清理孤儿行（历史数据 / 测试残留），否则 ADD CONSTRAINT 会失败
-- ---------------------------------------------------------------------------
DELETE FROM workspace_members wm
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = wm.user_id)
   OR NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = wm.workspace_id);

DELETE FROM api_keys k
WHERE NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = k.workspace_id)
   OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = k.created_by_user_id);

DELETE FROM site_account_tokens t
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = t.user_id);

DELETE FROM oauth_identities o
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = o.user_id);

DELETE FROM credit_ledger c
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = c.user_id);

DELETE FROM user_credit_accounts a
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = a.user_id);

DELETE FROM referral_codes r
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = r.user_id);

DELETE FROM credit_payment_orders o
WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.id = o.user_id);

DO $$
BEGIN
    IF to_regclass('public.sage_analysis_jobs') IS NOT NULL THEN
        DELETE FROM sage_analysis_jobs j
        WHERE NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = j.workspace_id)
           OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = j.trigger_user_id);
    END IF;
    IF to_regclass('public.sage_conversations') IS NOT NULL THEN
        DELETE FROM sage_conversations c
        WHERE NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = c.workspace_id)
           OR NOT EXISTS (SELECT 1 FROM users u WHERE u.id = c.user_id);
    END IF;
    IF to_regclass('public.sage_messages') IS NOT NULL THEN
        DELETE FROM sage_messages m
        WHERE NOT EXISTS (SELECT 1 FROM sage_conversations c WHERE c.id = m.conversation_id);
    END IF;
END $$;

UPDATE users u
SET preferred_workspace_id = NULL, updated_at = now()
WHERE preferred_workspace_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM workspaces w WHERE w.id = u.preferred_workspace_id);

-- ---------------------------------------------------------------------------
-- 外键（仅当不存在时添加；NOT VALID 避免全表扫描阻塞，随后 VALIDATE）
-- ---------------------------------------------------------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_workspace_members_workspace_id') THEN
        ALTER TABLE workspace_members
            ADD CONSTRAINT fk_workspace_members_workspace_id
            FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE workspace_members VALIDATE CONSTRAINT fk_workspace_members_workspace_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_workspace_members_user_id') THEN
        ALTER TABLE workspace_members
            ADD CONSTRAINT fk_workspace_members_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE workspace_members VALIDATE CONSTRAINT fk_workspace_members_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_api_keys_workspace_id') THEN
        ALTER TABLE api_keys
            ADD CONSTRAINT fk_api_keys_workspace_id
            FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE api_keys VALIDATE CONSTRAINT fk_api_keys_workspace_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_api_keys_created_by_user_id') THEN
        ALTER TABLE api_keys
            ADD CONSTRAINT fk_api_keys_created_by_user_id
            FOREIGN KEY (created_by_user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE api_keys VALIDATE CONSTRAINT fk_api_keys_created_by_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_site_account_tokens_user_id') THEN
        ALTER TABLE site_account_tokens
            ADD CONSTRAINT fk_site_account_tokens_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE site_account_tokens VALIDATE CONSTRAINT fk_site_account_tokens_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_oauth_identities_user_id') THEN
        ALTER TABLE oauth_identities
            ADD CONSTRAINT fk_oauth_identities_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE oauth_identities VALIDATE CONSTRAINT fk_oauth_identities_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_credit_ledger_user_id') THEN
        ALTER TABLE credit_ledger
            ADD CONSTRAINT fk_credit_ledger_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE credit_ledger VALIDATE CONSTRAINT fk_credit_ledger_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_user_credit_accounts_user_id') THEN
        ALTER TABLE user_credit_accounts
            ADD CONSTRAINT fk_user_credit_accounts_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE user_credit_accounts VALIDATE CONSTRAINT fk_user_credit_accounts_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_referral_codes_user_id') THEN
        ALTER TABLE referral_codes
            ADD CONSTRAINT fk_referral_codes_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE referral_codes VALIDATE CONSTRAINT fk_referral_codes_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_credit_payment_orders_user_id') THEN
        ALTER TABLE credit_payment_orders
            ADD CONSTRAINT fk_credit_payment_orders_user_id
            FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE credit_payment_orders VALIDATE CONSTRAINT fk_credit_payment_orders_user_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_trace_analysis_jobs_workspace_id') THEN
        ALTER TABLE sage_analysis_jobs
            ADD CONSTRAINT fk_trace_analysis_jobs_workspace_id
            FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE sage_analysis_jobs VALIDATE CONSTRAINT fk_trace_analysis_jobs_workspace_id;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_analyst_conversations_workspace_id') THEN
        ALTER TABLE sage_conversations
            ADD CONSTRAINT fk_analyst_conversations_workspace_id
            FOREIGN KEY (workspace_id) REFERENCES workspaces (id) ON DELETE CASCADE
            NOT VALID;
        ALTER TABLE sage_conversations VALIDATE CONSTRAINT fk_analyst_conversations_workspace_id;
    END IF;
END $$;
