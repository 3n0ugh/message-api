-- name: GetUnsentMessages :many
UPDATE messages
SET status = 'PROCESSING', locked_at = NOW()
WHERE id IN (
    SELECT id FROM messages
    WHERE status = 'UNSENT'
    ORDER BY created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
RETURNING id, content, recipient, status, created_at, external_id, sent_at;