-- name: CreateFile :one
INSERT INTO files (name, path, size, mime_type, user_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, path, size, mime_type, user_id, created_at;

-- name: GetFileByID :one
SELECT id, name, path, size, mime_type, user_id, created_at
FROM files
WHERE id = $1 LIMIT 1;

-- name: ListFiles :many
SELECT id, name, path, size, mime_type, user_id, created_at
FROM files
WHERE user_id = $1
ORDER BY created_at DESC;
