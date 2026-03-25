-- name: ListProviders :many
SELECT * FROM providers WHERE enabled = true ORDER BY name;

-- name: GetProviderByID :one
SELECT * FROM providers WHERE id = $1;

-- name: CreateProvider :one
INSERT INTO providers (name, type, config, enabled)
VALUES ($1, $2, $3, $4)
RETURNING *;
