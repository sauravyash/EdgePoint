package provider

import (
	"context"
	"os"
)

// VultrProvider is a disabled-by-default skeleton (set VULTR_API_KEY to enable later).
type VultrProvider struct {
	apiKey string
}

func NewVultrFromEnv() *VultrProvider {
	return &VultrProvider{apiKey: os.Getenv("VULTR_API_KEY")}
}

func (p *VultrProvider) configured() bool {
	return p.apiKey != ""
}

func (p *VultrProvider) ListRegions(ctx context.Context) ([]Region, error) {
	if !p.configured() {
		return nil, ErrNotConfigured
	}
	return nil, ErrNotConfigured
}

func (p *VultrProvider) ProvisionExecution(ctx context.Context, in ProvisionInput) (ExecutionRef, error) {
	if !p.configured() {
		return ExecutionRef{}, ErrNotConfigured
	}
	return ExecutionRef{}, ErrNotConfigured
}

func (p *VultrProvider) GetExecutionStatus(ctx context.Context, ref ExecutionRef) (ExecutionStatus, error) {
	if !p.configured() {
		return "", ErrNotConfigured
	}
	return "", ErrNotConfigured
}

func (p *VultrProvider) RequestTermination(ctx context.Context, ref ExecutionRef) error {
	if !p.configured() {
		return ErrNotConfigured
	}
	return ErrNotConfigured
}

func (p *VultrProvider) FinalizeTermination(ctx context.Context, ref ExecutionRef) error {
	if !p.configured() {
		return ErrNotConfigured
	}
	return ErrNotConfigured
}
