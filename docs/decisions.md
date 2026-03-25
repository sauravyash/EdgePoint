# Decisions

1. **Monolithic control plane** — Single API process with colocated HTTP + enqueue; worker is a separate binary sharing `internal/` packages.
2. **API key format** — `UUID.secret`; only the secret is bcrypt-hashed; lookup is by key id (UUID) embedded in the plaintext token.
3. **Agent token** — Same delimiter pattern; bcrypt hash stored on `executions.agent_token_hash`; claim uses `SELECT … FOR UPDATE SKIP LOCKED` to avoid double assignment.
4. **Mock provisioning in DB** — No in-memory provider state; Postgres rows are visible to API, worker, and agent concurrently.
5. **Bootstrap token** — Shared secret (`EDGEPOINT_AGENT_BOOTSTRAP_TOKEN`) for local/dev agent registration; rotate for any shared environment.
6. **Migrations** — golang-migrate with `pgx5://` DSN; API and worker both run `Up` on startup for simpler compose UX.
