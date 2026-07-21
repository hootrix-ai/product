-- =============================================================================
-- MySQL legacy 表清理（主站已强制 PostgreSQL，此脚本仅对旧 MySQL 库执行）
-- 执行前请备份；确认无其他服务（除已迁移的 trace-collector 独立库外）仍依赖这些表。
--
--   mysql -h … -u … -p copilot_engine_dev < data/drop_mysql_legacy.sql
-- =============================================================================

SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS tool_tags;
DROP TABLE IF EXISTS tool_categories;
DROP TABLE IF EXISTS tool_ai;
DROP TABLE IF EXISTS app;
DROP TABLE IF EXISTS user;

SET FOREIGN_KEY_CHECKS = 1;
