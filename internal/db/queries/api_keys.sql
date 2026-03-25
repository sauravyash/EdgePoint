-- name: CreateAPIKey :one
INSERT INTO api_keys (project_id, name, key_prefix, key_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateAPIKeyWithID :one
INSERT INTO api_keys (id, project_id, name, key_prefix, key_hash)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListAPIKeysByProject :many
SELECT id, project_id, name, key_prefix, created_at, revoked_at
FROM api_keys
WHERE project_id = $1 AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: GetAPIKeyByID :one
SELECT * FROM api_keys
WHERE id = $1 AND revoked_at IS NULL;
