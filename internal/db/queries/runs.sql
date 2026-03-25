-- name: CreateRun :one
INSERT INTO runs (project_id, status, job_type, spec, timeout_seconds)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetRunByID :one
SELECT * FROM runs WHERE id = $1;

-- name: GetRunByIDForProject :one
SELECT * FROM runs WHERE id = $1 AND project_id = $2;

-- name: ListRunsByProject :many
SELECT * FROM runs
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateRunStatus :one
UPDATE runs SET status = $2, updated_at = now(),
    started_at = CASE WHEN $3::boolean THEN COALESCE(started_at, now()) ELSE started_at END,
    finished_at = CASE WHEN $4::boolean THEN now() ELSE finished_at END
WHERE id = $1
RETURNING *;

-- name: CountRunsByProject :one
SELECT COUNT(*) FROM runs WHERE project_id = $1;

-- name: ListRunTargetsByRun :many
SELECT * FROM run_targets WHERE run_id = $1 ORDER BY created_at;

-- name: CreateRunTarget :one
INSERT INTO run_targets (run_id, region_id, status)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetRunTargetByID :one
SELECT * FROM run_targets WHERE id = $1;

-- name: GetRunTargetByIDForUpdate :one
SELECT * FROM run_targets WHERE id = $1 FOR UPDATE;

-- name: UpdateRunTargetStatus :one
UPDATE run_targets SET status = $2, updated_at = now(),
    started_at = CASE WHEN $3::boolean THEN COALESCE(started_at, now()) ELSE started_at END,
    finished_at = CASE WHEN $4::boolean THEN now() ELSE finished_at END,
    error_message = COALESCE($5, error_message)
WHERE id = $1
RETURNING *;

-- name: ListRunTargetsByRunForUpdate :many
SELECT * FROM run_targets WHERE run_id = $1 FOR UPDATE;

-- name: InsertRunEvent :one
INSERT INTO run_events (run_id, event_type, payload)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListRunEvents :many
SELECT * FROM run_events WHERE run_id = $1 ORDER BY created_at ASC;

-- name: CountRunsByStatus :many
SELECT status, COUNT(*)::bigint AS cnt FROM runs GROUP BY status;

-- name: ListRunTargetStatusesForRun :many
SELECT id, status FROM run_targets WHERE run_id = $1;
