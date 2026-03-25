# GitHub Action

The composite action lives at [`apps/github-action/action.yml`](../apps/github-action/action.yml). It uses `curl` and `jq` only.

## Inputs

| Input | Description |
|-------|-------------|
| `api_url` | Base URL of the EdgePoint API |
| `api_key` | Full API key (`uuid.secret`, same string as `Authorization: Bearer`) |
| `job_type` | `http_probe` or `shell` |
| `regions_csv` | Comma-separated region slugs (e.g. `local-a,local-b`) |
| `spec_json` | JSON object matching the job spec (see [runtime-model.md](runtime-model.md)) |
| `wait_seconds` | If non-zero, poll `GET /v1/runs/{id}` until terminal or timeout |

## Outputs

- `run_id` — UUID of the created run.

## Example workflow

```yaml
on: [push]
jobs:
  edge:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: ./apps/github-action
        with:
          api_url: https://your-edgepoint.example.com
          api_key: ${{ secrets.EDGEPOINT_API_KEY }}
          job_type: http_probe
          regions_csv: local-a
          spec_json: '{"method":"GET","url":"https://example.com","expected_status":200}'
          wait_seconds: "600"
```

The job fails if the run ends in `failed`, `timed_out`, or `partial_failure`.
