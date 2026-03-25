# HTTP API (`/v1`)

## Authentication

- **User/API routes**: `Authorization: Bearer <api_key>` where `<api_key>` is `UUID` + `.` + secret (returned once when the key is created).
- **Agent routes** (except register): `Authorization: Bearer <execution_uuid>.<agent_secret>` returned by `POST /v1/agent/register`.

## Public (API key)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/runs` | Create run (`job_type`, `spec`, `regions[]`, `timeout_seconds`) |
| GET | `/v1/runs` | List runs (project scoped) |
| GET | `/v1/runs/{id}` | Run + targets |
| POST | `/v1/runs/{id}/cancel` | Cancel |
| GET | `/v1/runs/{id}/events` | Events |
| GET | `/v1/runs/{id}/logs` | Log chunks (`after_seq`, `limit`) |
| GET | `/v1/runs/{id}/artifacts` | Artifact metadata |
| GET | `/v1/providers` | Providers |
| GET | `/v1/regions` | Regions |
| POST | `/v1/api-keys` | Create key (`name`) — response includes plaintext `key` once |
| GET | `/v1/api-keys` | List keys (no secrets) |

## Agent

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/agent/register` | Body: `bootstrap_token`, `region_slug`, optional `hostname` |
| POST | `/v1/agent/{execution_id}/heartbeat` | |
| GET | `/v1/agent/{execution_id}/job` | Job spec + `job_type` |
| POST | `/v1/agent/{execution_id}/logs` | Body: `{ "chunks": [{ "seq", "stream", "content" }] }` |
| POST | `/v1/agent/{execution_id}/artifacts` | Body: `name`, `content_type`, `size_bytes` → presigned `upload_url` |
| POST | `/v1/agent/{execution_id}/status` | No-op hook (reserved) |
| POST | `/v1/agent/{execution_id}/complete` | Body: `exit_code`, `probe_ok` |

Health: `GET /healthz`.
