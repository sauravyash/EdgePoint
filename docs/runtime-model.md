# Runtime model

## Job types

### `http_probe`

`spec` fields (JSON):

| Field | Type | Description |
|-------|------|-------------|
| `method` | string | Default `GET` |
| `url` | string | Required |
| `headers` | object | Optional string map |
| `expected_status` | int | Default `200` |
| `timeout_ms` | int | Default `10000` |
| `body` | string | Optional request body |

Completion: API uses `probe_ok` to choose passed vs failed.

### `shell`

| Field | Type | Description |
|-------|------|-------------|
| `command` | string[] | argv (required) |
| `env` | object | Optional env map |
| `working_dir` | string | Optional cwd |
| `timeout` | int | Seconds, default `300` |

Completion: `exit_code == 0` → passed.

### `playwright` (future)

Reserved; not implemented in MVP.

## Agent loop

1. `POST /v1/agent/register` with bootstrap token + region → `execution_id` + `agent_token`.
2. Poll `GET .../job` until `job_type` and `spec` are present (starts execution + target `running`, run `running` on first fetch).
3. Execute job; `POST .../logs` with chunked stdout/stderr (`seq` must be unique per execution).
4. Optional: `POST .../artifacts` → `PUT` to `upload_url`.
5. `POST .../complete` with `exit_code` / `probe_ok`.
6. Worker finalizes run (aggregate target outcomes, teardown → terminated).
