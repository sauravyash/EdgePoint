-- name: InsertArtifact :one
INSERT INTO artifacts (execution_id, name, s3_key, size_bytes, content_type)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListArtifactsByExecutionIDs :many
SELECT a.* FROM artifacts a
WHERE a.execution_id = ANY($1::uuid[])
ORDER BY a.created_at;

-- name: ListArtifactsForRun :many
SELECT a.* FROM artifacts a
JOIN executions e ON e.id = a.execution_id
JOIN run_targets rt ON rt.id = e.run_target_id
WHERE rt.run_id = $1
ORDER BY a.created_at;
