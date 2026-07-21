-- 005: Trace/Sage 数据保留天数（用户可配置，NULL = 平台默认）
ALTER TABLE users ADD COLUMN IF NOT EXISTS trace_retention_days INT;
COMMENT ON COLUMN users.trace_retention_days IS 'Trace/Sage 数据保留天数；NULL=平台默认';
