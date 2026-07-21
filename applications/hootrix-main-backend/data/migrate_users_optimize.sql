-- =============================================================================
-- users 表结构优化迁移（自旧版 ux_site_users_* / VARCHAR email 升级）
-- 在已有库上执行：psql -h … -U … -d hootrix -f data/migrate_users_optimize.sql
-- 全新库请直接使用 data/table.sql。
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS citext;

-- 旧索引（若存在）
DROP INDEX IF EXISTS ux_site_users_public_id;
DROP INDEX IF EXISTS ux_site_users_email;
DROP INDEX IF EXISTS ux_site_users_phone;

-- 列类型与约束
ALTER TABLE users
    ALTER COLUMN public_id SET DEFAULT gen_random_uuid(),
    ALTER COLUMN email TYPE CITEXT USING email::citext,
    ALTER COLUMN phone TYPE VARCHAR(20),
    ALTER COLUMN password_hash DROP NOT NULL,
    ALTER COLUMN password_hash DROP DEFAULT,
    ALTER COLUMN display_name TYPE VARCHAR(100),
    ALTER COLUMN display_name DROP NOT NULL,
    ALTER COLUMN display_name DROP DEFAULT,
    ALTER COLUMN avatar_url TYPE VARCHAR(255),
    ALTER COLUMN avatar_url DROP NOT NULL,
    ALTER COLUMN avatar_url DROP DEFAULT,
    ALTER COLUMN timezone TYPE VARCHAR(64),
    ALTER COLUMN timezone SET DEFAULT 'UTC',
    ALTER COLUMN timezone SET NOT NULL,
    ALTER COLUMN locale TYPE VARCHAR(10),
    ALTER COLUMN locale SET DEFAULT 'en-US',
    ALTER COLUMN locale SET NOT NULL,
    ALTER COLUMN created_at SET DEFAULT now(),
    ALTER COLUMN created_at SET NOT NULL,
    ALTER COLUMN updated_at SET DEFAULT now(),
    ALTER COLUMN updated_at SET NOT NULL;

UPDATE users SET timezone = 'UTC' WHERE timezone IS NULL OR timezone = '';
UPDATE users SET locale = 'en-US' WHERE locale IS NULL OR locale = '' OR locale = 'en';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'users_preferred_workspace_id_fkey'
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT users_preferred_workspace_id_fkey
            FOREIGN KEY (preferred_workspace_id)
            REFERENCES workspaces (id)
            ON DELETE SET NULL;
    END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS ux_users_public_id ON users (public_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_users_email ON users (email) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS ux_users_phone ON users (phone) WHERE phone IS NOT NULL;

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
COMMENT ON INDEX ux_users_public_id IS '公开用户ID唯一索引';
COMMENT ON INDEX ux_users_email IS '邮箱唯一索引（忽略NULL）';
COMMENT ON INDEX ux_users_phone IS '手机号唯一索引（忽略NULL）';
