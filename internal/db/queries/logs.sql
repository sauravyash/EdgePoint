-- name: InsertLogChunk :one
INSERT INTO log_chunks (execution_id, seq, stream, content)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: MaxLogSeq :one
SELECT COALESCE(MAX(seq), 0)::bigint AS max_seq FROM log_chunks WHERE execution_id = $1;

-- name: ListLogChunksForRun :many
SELECT lc.id, lc.execution_id, lc.seq, lc.stream, lc.content, lc.created_at
FROM log_chunks lc
JOIN executions e ON e.id = lc.execution_id
JOIN run_targets rt ON rt.id = e.run_target_id
WHERE rt.run_id = $1 AND lc.seq > $2
ORDER BY lc.seq ASC
LIMIT $3;

-- name: ListLogChunksSince :many
SELECT * FROM log_chunks
WHERE execution_id = $1 AND seq > $2
ORDER BY seq ASC
LIMIT $3;
