-- name: CreateExecution :one
INSERT INTO executions (run_target_id, provider_ref, status, job_payload)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetExecutionByID :one
SELECT * FROM executions WHERE id = $1;

-- name: GetExecutionByRunTargetID :one
SELECT * FROM executions WHERE run_target_id = $1;

-- name: GetExecutionByIDForUpdate :one
SELECT * FROM executions WHERE id = $1 FOR UPDATE;

-- name: UpdateExecutionStatus :one
UPDATE executions SET status = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: SetExecutionAgent :one
UPDATE executions
SET agent_token_hash = $2,
    agent_hostname = $3,
    registered_at = now(),
    status = $4,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateExecutionHeartbeat :exec
UPDATE executions SET last_heartbeat_at = now(), updated_at = now() WHERE id = $1;

-- name: UpdateExecutionComplete :one
UPDATE executions
SET status = $2,
    exit_code = $3,
    probe_ok = $4,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListAwaitingAgentByRegion :many
SELECT e.* FROM executions e
JOIN run_targets rt ON rt.id = e.run_target_id
JOIN regions r ON r.id = rt.region_id
WHERE r.slug = $1
  AND e.status = 'awaiting_agent'
  AND e.agent_token_hash IS NULL
ORDER BY e.created_at ASC
LIMIT 10;

-- name: CountActiveExecutions :one
SELECT COUNT(*) FROM executions
WHERE status IN ('pending', 'awaiting_agent', 'running', 'teardown');

-- name: GetRunIDForExecution :one
SELECT rt.run_id FROM executions e
JOIN run_targets rt ON rt.id = e.run_target_id
WHERE e.id = $1;

-- name: ClaimAwaitingExecution :one
WITH picked AS (
    SELECT e.id
    FROM executions e
    JOIN run_targets rt ON rt.id = e.run_target_id
    JOIN regions r ON r.id = rt.region_id
    WHERE r.slug = $1
      AND e.status = 'awaiting_agent'
      AND e.agent_token_hash IS NULL
    ORDER BY e.created_at ASC
    LIMIT 1
    FOR UPDATE OF e SKIP LOCKED
)
UPDATE executions e
SET agent_token_hash = $2,
    agent_hostname = $3,
    registered_at = now(),
    updated_at = now()
FROM picked
WHERE e.id = picked.id
RETURNING e.*;

-- name: ListExecutionIDsForRun :many
SELECT e.id FROM executions e
JOIN run_targets rt ON rt.id = e.run_target_id
WHERE rt.run_id = $1;
