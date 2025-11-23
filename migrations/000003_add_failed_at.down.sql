DROP INDEX IF EXISTS idx_messages_failed_at;
ALTER TABLE messages DROP COLUMN IF EXISTS failed_at;

