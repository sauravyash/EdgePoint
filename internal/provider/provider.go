package provider

import (
	"context"
	"errors"
)

var ErrNotConfigured = errors.New("provider not configured")

type Region struct {
	ID       string
	Slug     string
	Name     string
	Provider string
}

type ExecutionRef struct {
	ID string
}

type ExecutionStatus string

const (
	StatusPending       ExecutionStatus = "pending"
	StatusAwaitingAgent ExecutionStatus = "awaiting_agent"
	StatusRunning       ExecutionStatus = "running"
	StatusSucceeded     ExecutionStatus = "succeeded"
	StatusFailed        ExecutionStatus = "failed"
)

type ProvisionInput struct {
	RunTargetID string
	RegionSlug  string
	JobPayload  []byte
}

// Provider provisions short-lived executions (direct cloud API; no Terraform).
type Provider interface {
	ListRegions(ctx context.Context) ([]Region, error)
	ProvisionExecution(ctx context.Context, in ProvisionInput) (ExecutionRef, error)
	GetExecutionStatus(ctx context.Context, ref ExecutionRef) (ExecutionStatus, error)
	RequestTermination(ctx context.Context, ref ExecutionRef) error
	FinalizeTermination(ctx context.Context, ref ExecutionRef) error
}
