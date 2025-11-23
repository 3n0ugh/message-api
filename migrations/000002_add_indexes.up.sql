CREATE INDEX IF NOT EXISTS idx_messages_locked_at ON messages (locked_at) WHERE status = 'PROCESSING';
CREATE INDEX IF NOT EXISTS idx_messages_external_id ON messages (external_id) WHERE external_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages (created_at);
CREATE INDEX IF NOT EXISTS idx_status_created ON messages (status, created_at);

