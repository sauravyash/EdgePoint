package provider

import (
	"context"
)

// MockProvider persists execution state via the control plane DB; worker writes rows.
// This type exists for interface symmetry; provisioning is implemented in the worker against sqlc.
type MockProvider struct{}

func (MockProvider) ListRegions(ctx context.Context) ([]Region, error) {
	return nil, nil
}

func (MockProvider) ProvisionExecution(ctx context.Context, in ProvisionInput) (ExecutionRef, error) {
	return ExecutionRef{ID: "mock-inline"}, nil
}

func (MockProvider) GetExecutionStatus(ctx context.Context, ref ExecutionRef) (ExecutionStatus, error) {
	return StatusAwaitingAgent, nil
}

func (MockProvider) RequestTermination(ctx context.Context, ref ExecutionRef) error {
	return nil
}

func (MockProvider) FinalizeTermination(ctx context.Context, ref ExecutionRef) error {
	return nil
}
