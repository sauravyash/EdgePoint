-- name: CreateProject :one
INSERT INTO projects (organization_id, name, slug)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetProjectByID :one
SELECT * FROM projects WHERE id = $1;

-- name: ListProjectsByOrg :many
SELECT * FROM projects
WHERE organization_id = $1
ORDER BY created_at DESC;
