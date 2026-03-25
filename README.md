# EdgePoint

EdgePoint is an **API-first control plane** for **ephemeral regional edge validation** in CI/CD. You create a *run* in one or more regions; a short-lived *agent* executes an `http_probe` or `shell` job, streams logs, can upload artifacts to S3-compatible storage (MinIO locally), and the control plane persists status and tears down execution records.

This is **not** a VPN product and **not** a full CI platform.

## Requirements

- Docker & Docker Compose (for `make dev`)
- Go 1.22+ (for local `go test`, `go run`, CLI)

## Quick start (Docker)

1. Copy [`.env.example`](.env.example) to `.env`.
2. `make dev` — starts Postgres, Redis, MinIO, API, worker, web UI, and one agent (region `local-a`).
3. In another terminal, `make seed` — prints a **project id** and **API key** (plaintext once). Add them to `.env`:
   - `EDGEPOINT_DEFAULT_PROJECT_ID=<project_id>`
   - `EDGEPOINT_API_KEY=<key>` (for the web dashboard container)
4. Open `http://localhost:3000` (runs, API keys, providers/regions).
5. API: `http://localhost:8080`, metrics: `http://localhost:9090/metrics`.

## Mock provider

Locally, provisioning is handled by the **worker**: each run target moves `queued → provisioning → awaiting_agent`, an `executions` row is created with `job_payload` copied from the run’s `spec`, and an agent **registers** with `EDGEPOINT_AGENT_BOOTSTRAP_TOKEN` + region slug to claim work. No real cloud VMs are created.

## CLI (`edgevalidate`)

```bash
go build -o edgevalidate ./apps/cli

export EDGEPOINT_API_KEY=...   # from seed
./edgevalidate --api-url http://localhost:8080 runs list
./edgevalidate run http --url https://example.com --region local-a --wait --follow-logs
./edgevalidate run shell --region local-a --command sh --command -c --command "echo hi"
./edgevalidate runs get <id>
./edgevalidate runs cancel <id>
./edgevalidate logs <id>
./edgevalidate artifacts list <id>
./edgevalidate api-key create --name ci
```

Non-zero exit codes: `failed`, `timed_out`, `partial_failure` (when using `runs get` / `--wait`).

## GitHub Action

See [`docs/github-action.md`](docs/github-action.md) and [`apps/github-action/action.yml`](apps/github-action/action.yml).

## Docs

| Doc | Purpose |
|-----|---------|
| [docs/architecture.md](docs/architecture.md) | Components |
| [docs/local-development.md](docs/local-development.md) | Ports, env, troubleshooting |
| [docs/api.md](docs/api.md) | Auth & endpoints |
| [docs/provider-interface.md](docs/provider-interface.md) | Provider abstraction |
| [docs/runtime-model.md](docs/runtime-model.md) | Job types & agent loop |
| [docs/decisions.md](docs/decisions.md) | ADR-style notes |
| [docs/github-action.md](docs/github-action.md) | Action usage |

## Make targets

| Target | Description |
|--------|-------------|
| `make dev` | `docker compose up --build` |
| `make test` | `go test ./...` |
| `make lint` | `go vet ./...` |
| `make seed` | Seed org, project, mock provider, regions, API key |
| `make format` | `gofmt` (excludes generated sqlc) |
| `make sqlc` | `sqlc generate` |

## Repo layout

- `apps/api`, `apps/worker`, `apps/agent`, `apps/cli`, `apps/web`, `apps/github-action`
- `internal/` — implementation (HTTP API, queue handlers, orchestrator, storage, etc.)
- `migrations/` — Postgres schema (golang-migrate)
- `docs/` — documentation
