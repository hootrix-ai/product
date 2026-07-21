-- 006: retention settings moved to trace-collector user_retention_settings
ALTER TABLE users DROP COLUMN IF EXISTS trace_retention_days;
