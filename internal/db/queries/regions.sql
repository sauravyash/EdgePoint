-- name: ListRegions :many
SELECT r.* FROM regions r
JOIN providers p ON p.id = r.provider_id
WHERE p.enabled = true
ORDER BY p.name, r.slug;

-- name: ListRegionsByProvider :many
SELECT * FROM regions WHERE provider_id = $1 ORDER BY slug;

-- name: GetRegionByID :one
SELECT * FROM regions WHERE id = $1;

-- name: GetRegionByProviderSlug :one
SELECT r.* FROM regions r
JOIN providers p ON p.id = r.provider_id
WHERE p.id = $1 AND r.slug = $2;

-- name: GetRegionBySlugGlobal :one
SELECT r.* FROM regions r
JOIN providers p ON p.id = r.provider_id
WHERE r.slug = $1 AND p.enabled = true
LIMIT 1;

-- name: CreateRegion :one
INSERT INTO regions (provider_id, slug, display_name)
VALUES ($1, $2, $3)
RETURNING *;
