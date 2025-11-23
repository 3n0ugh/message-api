ALTER TABLE messages
ADD COLUMN IF NOT EXISTS failed_at TIMESTAMP NULL;

CREATE INDEX IF NOT EXISTS idx_messages_failed_at ON messages (failed_at) WHERE status = 'FAILED';

