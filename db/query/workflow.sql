-- name: CreateWorkflow :one
INSERT INTO workflows (title, description, status, user_id)
VALUES ($1, $2, $3, $4)
RETURNING id, title, description, status, user_id, created_at, updated_at;

-- name: GetWorkflowByID :one
SELECT id, title, description, status, user_id, created_at, updated_at
FROM workflows
WHERE id = $1 LIMIT 1;

-- name: ListWorkflows :many
SELECT id, title, description, status, user_id, created_at, updated_at
FROM workflows
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateWorkflowStatus :one
UPDATE workflows
SET status = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING id, title, description, status, user_id, created_at, updated_at;
