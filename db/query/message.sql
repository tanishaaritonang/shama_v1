-- name: CreateMessage :one
INSERT INTO messages (content, channel, user_id)
VALUES ($1, $2, $3)
RETURNING id, content, channel, user_id, created_at;

-- name: ListMessagesByChannel :many
SELECT id, content, channel, user_id, created_at
FROM messages
WHERE channel = $1
ORDER BY created_at ASC;
