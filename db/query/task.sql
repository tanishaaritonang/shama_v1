-- name: CreateTask :one
INSERT INTO tasks (title, description, status, user_id)
VALUES ($1, $2, $3, $4)
RETURNING id, title, description, status, user_id, created_at, updated_at;

-- name: GetTaskByID :one
SELECT id, title, description, status, user_id, created_at, updated_at
FROM tasks
WHERE id = $1 LIMIT 1;

-- name: ListTasks :many
SELECT id, title, description, status, user_id, created_at, updated_at
FROM tasks
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateTask :one
UPDATE tasks
SET title = $2, description = $3, status = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, title, description, status, user_id, created_at, updated_at;
