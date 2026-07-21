-- =============================================================================
-- Hootrix 主站控制平面 · PostgreSQL 建表 DDL
-- =============================================================================
-- 与以下 Go 模型及 bootstrap 中 MigrateMainSiteModels（GORM AutoMigrate）对齐：
--   model/site_user.go            → users
--   model/site_workspace.go       → workspaces, workspace_members
--   model/site_api_key.go         → api_keys
--   model/site_account_token.go   → site_account_tokens
--   model/site_oauth_identity.go  → oauth_identities
--   model/site_announcement.go    → site_announcements
--   model/site_credit.go          → credit_* , referral_codes, user_credit_accounts
--   model/site_sage.go            → sage_*（8 表 + sage_messages_archive）
--
-- 完整 DDL 分文件：
--   data/table.sql         — 身份 / 工作空间 / 运营（本文件）
--   data/table_credit.sql  — 积分与计费（6 表）
--   data/table_sage.sql    — Sage 智能分析（8 表）
--   docs/db-main-site.md   — 表清单、命名映射、运维说明
--
-- 使用说明
--   1. 先创建数据库（与 conf/dev/pgsql.toml 中 DBName 一致，如 hootrix）。
--   2. 在目标库依次执行：
--        psql … -f data/table.sql
--        psql … -f data/table_credit.sql
--        psql … -f data/table_sage.sql
--   3. 若库为空，也可不跑本文件，直接启动后端一次；Postgres 下会自动 AutoMigrate 建表。
--   4. 已有旧版 users 表时，请执行 data/migrate_users_optimize.sql 升级。
--   5. 索引/外键/列变更见 data/migrations/ 目录。
--
-- 重装（清空业务表）时可按需取消注释 DROP 段，再执行全文。
-- =============================================================================

SET client_encoding = 'UTF8';

CREATE EXTENSION IF NOT EXISTS citext;

-- ---------------------------------------------------------------------------
-- 可选：清空主站业务表（子表 / 引用表在前）
-- ---------------------------------------------------------------------------
-- DROP TABLE IF EXISTS oauth_identities CASCADE;
-- DROP TABLE IF EXISTS site_account_tokens CASCADE;
-- DROP TABLE IF EXISTS api_keys CASCADE;
-- DROP TABLE IF EXISTS workspace_members CASCADE;
-- DROP TABLE IF EXISTS users CASCADE;
-- DROP TABLE IF EXISTS workspaces CASCADE;

-- ---------------------------------------------------------------------------
-- workspaces
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS workspaces (
    id         BIGSERIAL PRIMARY KEY,
    public_id  UUID NOT NULL,
    name       VARCHAR(255) NOT NULL,
    slug       VARCHAR(255) NOT NULL,
    plan       VARCHAR(64)  NOT NULL DEFAULT 'free',
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_site_workspaces_public_id
    ON workspaces (public_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_site_workspaces_slug
    ON workspaces (slug);

-- ---------------------------------------------------------------------------
-- users（与旧 MySQL `user` 表无关；主站新模型）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id                     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id              UUID NOT NULL DEFAULT gen_random_uuid(),
    email                  CITEXT,
    phone                  VARCHAR(20),
    password_hash          VARCHAR(255),
    email_verified_at      TIMESTAMPTZ,
    display_name           VARCHAR(100),
    avatar_url             VARCHAR(255),
    timezone               VARCHAR(64) NOT NULL DEFAULT 'UTC',
    locale                 VARCHAR(10) NOT NULL DEFAULT 'en-US',
    preferred_workspace_id BIGINT
        REFERENCES workspaces (id)
        ON DELETE SET NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE users IS '用户主表';

COMMENT ON COLUMN users.id IS '内部主键，仅系统内部使用';
COMMENT ON COLUMN users.public_id IS '对外公开用户ID，用于API和前端展示';
COMMENT ON COLUMN users.email IS '用户邮箱，大小写不敏感';
COMMENT ON COLUMN users.phone IS '用户手机号，E.164标准格式';
COMMENT ON COLUMN users.password_hash IS '密码哈希值，禁止存储明文密码';
COMMENT ON COLUMN users.email_verified_at IS '邮箱验证完成时间';
COMMENT ON COLUMN users.display_name IS '用户显示名称';
COMMENT ON COLUMN users.avatar_url IS '用户头像URL';
COMMENT ON COLUMN users.timezone IS '用户时区，例如Asia/Shanghai';
COMMENT ON COLUMN users.locale IS '用户语言，例如zh-CN、en-US';
COMMENT ON COLUMN users.preferred_workspace_id IS '用户默认进入的工作空间';
COMMENT ON COLUMN users.created_at IS '记录创建时间';
COMMENT ON COLUMN users.updated_at IS '记录最后更新时间';

CREATE UNIQUE INDEX IF NOT EXISTS ux_users_public_id
    ON users (public_id);
COMMENT ON INDEX ux_users_public_id IS '公开用户ID唯一索引';

CREATE UNIQUE INDEX IF NOT EXISTS ux_users_email
    ON users (email)
    WHERE email IS NOT NULL;
COMMENT ON INDEX ux_users_email IS '邮箱唯一索引（忽略NULL）';

CREATE UNIQUE INDEX IF NOT EXISTS ux_users_phone
    ON users (phone)
    WHERE phone IS NOT NULL;
COMMENT ON INDEX ux_users_phone IS '手机号唯一索引（忽略NULL）';

-- ---------------------------------------------------------------------------
-- workspace_members
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS workspace_members (
    id           BIGSERIAL PRIMARY KEY,
    workspace_id BIGINT NOT NULL,
    user_id      BIGINT NOT NULL,
    role         VARCHAR(32) NOT NULL,
    created_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_site_ws_member_ws_user
    ON workspace_members (workspace_id, user_id);

-- ---------------------------------------------------------------------------
-- api_keys
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS api_keys (
    id                BIGSERIAL PRIMARY KEY,
    public_id         UUID NOT NULL,
    workspace_id      BIGINT NOT NULL,
    created_by_user_id BIGINT NOT NULL,
    name              VARCHAR(128) NOT NULL,
    prefix            VARCHAR(64) NOT NULL,
    secret_hash       VARCHAR(128) NOT NULL,
    scopes            VARCHAR(512) NOT NULL DEFAULT '',
    last_used_at      TIMESTAMPTZ,
    revoked_at        TIMESTAMPTZ,
    created_at        TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_site_api_keys_public_id
    ON api_keys (public_id);
CREATE INDEX IF NOT EXISTS idx_site_api_keys_workspace
    ON api_keys (workspace_id);
CREATE INDEX IF NOT EXISTS idx_site_api_keys_prefix
    ON api_keys (prefix);
CREATE UNIQUE INDEX IF NOT EXISTS ux_site_api_keys_secret_hash
    ON api_keys (secret_hash);

-- ---------------------------------------------------------------------------
-- site_account_tokens（一次性令牌，仅存 SHA256）
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS site_account_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    kind       VARCHAR(32) NOT NULL,
    token_hash VARCHAR(64) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_site_account_tokens_user
    ON site_account_tokens (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_site_account_tokens_kind_hash
    ON site_account_tokens (kind, token_hash);

-- ---------------------------------------------------------------------------
-- oauth_identities
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS oauth_identities (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    provider   VARCHAR(32) NOT NULL,
    subject    VARCHAR(191) NOT NULL,
    email      VARCHAR(320) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_site_oauth_user
    ON oauth_identities (user_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_site_oauth_provider_subject
    ON oauth_identities (provider, subject);

-- ---------------------------------------------------------------------------
-- site_announcements（主站营销通告；公开 GET /api/v1/public/site-announcements）
-- tag_type: text | image
-- target_url: 外链 https://…；站内 /path#hash；纯锚点 #section-id
-- locale: '' 全语言；en；zh-CN
-- ---------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS site_announcements (
    id             BIGSERIAL PRIMARY KEY,
    tag_type       VARCHAR(16)  NOT NULL DEFAULT 'text',
    tag_text       VARCHAR(64)  NOT NULL DEFAULT '',
    tag_image_url  VARCHAR(2048) NOT NULL DEFAULT '',
    message        VARCHAR(512) NOT NULL,
    target_url     VARCHAR(2048) NOT NULL DEFAULT '',
    is_external    BOOLEAN      NOT NULL DEFAULT false,
    locale         VARCHAR(16)  NOT NULL DEFAULT '',
    sort_order     INT          NOT NULL DEFAULT 0,
    enabled        BOOLEAN      NOT NULL DEFAULT true,
    starts_at      TIMESTAMPTZ,
    ends_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ,
    updated_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_site_announcements_active
    ON site_announcements (enabled, locale, sort_order);

-- 示例（按需取消注释后执行）
-- INSERT INTO site_announcements (tag_type, tag_text, tag_image_url, message, target_url, is_external, locale, sort_order, enabled, created_at, updated_at)
-- VALUES ('text', '新的', '', 'AI路由器：现已推出独立版本', 'https://doc.hootrix.ai/', true, 'zh-CN', 0, true, NOW(), NOW());

-- =============================================================================
-- 说明：当前 GORM 模型未声明外键；若需级联约束，可自行 ALTER TABLE 增加
-- FOREIGN KEY（注意插入顺序与 ON DELETE 策略）。
-- =============================================================================
