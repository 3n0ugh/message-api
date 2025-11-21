CREATE TABLE IF NOT EXISTS messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content VARCHAR(160) NOT NULL,
    recipient VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'UNSENT',
    external_id VARCHAR(100),
    retry_count INT DEFAULT 0,
    locked_at TIMESTAMP NULL,
    sent_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_status_created ON messages (status, created_at);

INSERT INTO messages (content, recipient) VALUES
    ('serhat', '+905550000001'),
    ('3n0ugh', '+905550000002');