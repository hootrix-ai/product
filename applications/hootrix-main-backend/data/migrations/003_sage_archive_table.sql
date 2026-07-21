-- =============================================================================
-- 003: Sage 消息归档表（冷存储）
-- =============================================================================

CREATE TABLE IF NOT EXISTS sage_messages_archive (
    LIKE sage_messages INCLUDING ALL
);

COMMENT ON TABLE sage_messages_archive IS 'sage_messages 归档副本（超过保留期的历史消息）';

CREATE INDEX IF NOT EXISTS idx_sage_messages_archive_conv_created
    ON sage_messages_archive (conversation_id, created_at);
