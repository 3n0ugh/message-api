-- name: GetUnsentMessages :many
UPDATE messages
SET status = 'PROCESSING', locked_at = NOW()
WHERE id IN (
    SELECT id FROM messages
    WHERE status = 'UNSENT'
       OR (status = 'FAILED' AND retry_count < 3 AND failed_at < NOW() - INTERVAL '5 minutes')
    ORDER BY created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
RETURNING id, content, recipient, status, created_at, external_id, sent_at, retry_count;

-- name: UpdateStatus :exec
UPDATE messages
SET status = $2
WHERE id = $1;

-- name: UpdateStatusWithRetry :exec
UPDATE messages
SET status = $2, retry_count = retry_count + 1, failed_at = CASE WHEN $2 = 'FAILED' THEN NOW() ELSE failed_at END
WHERE id = $1;

-- name: MarkAsSent :exec
UPDATE messages
SET status = 'SENT',
    external_id = $2,
    sent_at = NOW()
WHERE id = $1;

-- name: GetSentMessagesWithCursor :many
SELECT id, content, recipient, status, created_at, external_id, sent_at
FROM messages
WHERE status = 'SENT'
  AND (sqlc.narg('cursor') IS NULL OR sent_at < sqlc.narg('cursor'))
ORDER BY sent_at DESC
LIMIT sqlc.arg('limit');

-- name: ResetStuckProcessingMessages :one
WITH updated AS (
    UPDATE messages
    SET status = 'UNSENT', locked_at = NULL
    WHERE status = 'PROCESSING'
      AND locked_at < NOW() - INTERVAL '5 minutes'
    RETURNING id
)
SELECT COUNT(*)::bigint as affected_rows FROM updated;

-- name: CountUnsentMessages :one
SELECT COUNT(*)::bigint as count
FROM messages
WHERE status = 'UNSENT'
   OR (status = 'FAILED' AND retry_count < 3 AND failed_at < NOW() - INTERVAL '5 minutes');