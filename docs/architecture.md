# Architecture

```mermaid
flowchart LR
  CLI[CLI edgevalidate]
  Web[Next.js dashboard]
  API[apps/api chi]
  Worker[apps/worker asynq]
  Agent[apps/agent]
  PG[(Postgres)]
  RD[(Redis)]
  S3[(MinIO S3)]
  CLI --> API
  Web --> API
  API --> PG
  API --> RD
  Worker --> PG
  Worker --> RD
  Agent --> API
  API --> S3
```

- **API** serves `/v1` (API-key routes + agent routes), runs migrations on startup, exposes Prometheus metrics on `EDGEPOINT_METRICS_ADDR`.
- **Worker** consumes asynq tasks: provision run targets (mock provider path writes `executions` + transitions), finalize runs, cancel runs.
- **Agent** registers with bootstrap token + region, polls job, executes `http_probe` or `shell`, posts logs and completion.
- **Postgres** is the source of truth for runs, targets, executions, logs, artifacts metadata.
- **MinIO** stores artifact bytes; the API returns presigned PUT URLs to agents.
