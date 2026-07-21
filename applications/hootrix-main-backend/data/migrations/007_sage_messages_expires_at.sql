-- Per-message retention expiry (write-time lock). Legacy rows get migration_now + 30d grace.
ALTER TABLE sage_messages ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_sage_messages_expires ON sage_messages (expires_at)
    WHERE expires_at IS NOT NULL;

UPDATE sage_messages
SET expires_at = NOW() AT TIME ZONE 'UTC' + INTERVAL '30 days'
WHERE expires_at IS NULL;

ALTER TABLE sage_messages_archive ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ;

UPDATE sage_messages_archive
SET expires_at = NOW() AT TIME ZONE 'UTC' + INTERVAL '30 days'
WHERE expires_at IS NULL;
