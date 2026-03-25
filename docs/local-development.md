# Local development

## Docker Compose

`make dev` runs [docker-compose.yml](../docker-compose.yml):

| Service | Port | Notes |
|---------|------|--------|
| postgres | 5432 | User/db `edgepoint` |
| redis | 6379 | asynq broker |
| minio | 9000, 9001 | Console on 9001 |
| api | 8080, 9090 | API + `/metrics` |
| web | 3000 | Next.js |
| worker | — | asynq consumer |
| agent | — | `EDGEPOINT_REGION=local-a` |

Copy [.env.example](../.env.example) to `.env`. After `make seed`, set `EDGEPOINT_DEFAULT_PROJECT_ID` and `EDGEPOINT_API_KEY` so the web app can call the API.

## Tests

- `make test` runs the fast suite (`go test ./...`) and does not require Docker.
- `make test-integration` runs Docker-backed integration tests (`go test -tags=integration ./... -count=1`).
- If Testcontainers cannot start helper containers in your environment, you can try `TESTCONTAINERS_RYUK_DISABLED=true`.

## Native Go (no Docker)

1. Start Postgres and Redis locally; set `EDGEPOINT_DATABASE_URL`, `EDGEPOINT_REDIS_ADDR`.
2. `sqlc generate` if you change queries.
3. `go run ./apps/api` and `go run ./apps/worker` in separate terminals.
4. `go run ./cmd/seed` once.

Migrations run automatically when the API (or worker) starts, using `EDGEPOINT_MIGRATIONS_DIR` (default `migrations` relative to process working directory).

## Troubleshooting

- **Agent stuck on register**: ensure worker is running and a run exists with a target in `awaiting_agent` for the agent’s region.
- **Web empty**: set `EDGEPOINT_API_KEY` in the web container environment (same key as CLI).
- **MinIO errors**: ensure `EDGEPOINT_MINIO_*` matches compose and the API can resolve `minio:9000` from inside Docker.