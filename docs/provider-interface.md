# Provider interface

Go interface in [`internal/provider/provider.go`](../internal/provider/provider.go):

- `ListRegions`
- `ProvisionExecution`
- `GetExecutionStatus`
- `RequestTermination`
- `FinalizeTermination`

## Mock (local)

Provisioning is implemented **inside the worker** for the MVP: it creates an `executions` row with `provider_ref` like `mock-<uuid>`, sets `job_payload` from the parent run’s `spec`, and moves the target to `awaiting_agent`. The [`MockProvider`](../internal/provider/mock.go) type exists for symmetry/tests; live provisioning does not call cloud APIs.

## Vultr skeleton

[`internal/provider/vultr.go`](../internal/provider/vultr.go) returns `ErrNotConfigured` unless `VULTR_API_KEY` is set. No Terraform; future work would call Vultr HTTP APIs directly per execution.
