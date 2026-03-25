-- name: InsertUsageRecord :one
INSERT INTO usage_records (organization_id, project_id, run_id, metric, value)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;
