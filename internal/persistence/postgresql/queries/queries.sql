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

-- name: UpdateStatus :exec
UPDATE messages
SET status = $2
WHERE id = $1;

-- name: MarkAsSent :exec
UPDATE messages
SET status = 'SENT',
    external_id = $2,
    sent_at = NOW()
WHERE id = $1;

-- name: GetSentMessages :many
SELECT id, content, recipient, status, created_at, external_id, sent_at
FROM messages
WHERE status = 'SENT'
ORDER BY sent_at DESC
LIMIT $1 OFFSET $2;