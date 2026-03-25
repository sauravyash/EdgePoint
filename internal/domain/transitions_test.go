package domain

import (
	"testing"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
)

func TestCanTransitionRunTable(t *testing.T) {
	cases := []struct {
		name string
		from sqlcdb.RunStatus
		to   sqlcdb.RunStatus
		ok   bool
	}{
		{"same status", sqlcdb.RunStatusQueued, sqlcdb.RunStatusQueued, true},
		{"queued->provisioning", sqlcdb.RunStatusQueued, sqlcdb.RunStatusProvisioning, true},
		{"queued->canceled", sqlcdb.RunStatusQueued, sqlcdb.RunStatusCanceled, true},
		{"queued->running illegal", sqlcdb.RunStatusQueued, sqlcdb.RunStatusRunning, false},
		{"provisioning->running", sqlcdb.RunStatusProvisioning, sqlcdb.RunStatusRunning, true},
		{"provisioning->failed", sqlcdb.RunStatusProvisioning, sqlcdb.RunStatusFailed, true},
		{"provisioning->timed_out", sqlcdb.RunStatusProvisioning, sqlcdb.RunStatusTimedOut, true},
		{"provisioning->passed", sqlcdb.RunStatusProvisioning, sqlcdb.RunStatusPassed, true},
		{"running->passed", sqlcdb.RunStatusRunning, sqlcdb.RunStatusPassed, true},
		{"running->partial_failure", sqlcdb.RunStatusRunning, sqlcdb.RunStatusPartialFailure, true},
		{"passed->queued illegal", sqlcdb.RunStatusPassed, sqlcdb.RunStatusQueued, false},
		{"failed->running illegal", sqlcdb.RunStatusFailed, sqlcdb.RunStatusRunning, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransitionRun(tc.from, tc.to); got != tc.ok {
				t.Fatalf("expected %v got %v for %s -> %s", tc.ok, got, tc.from, tc.to)
			}
		})
	}
}

func TestCanTransitionTargetTable(t *testing.T) {
	cases := []struct {
		name string
		from sqlcdb.RunTargetStatus
		to   sqlcdb.RunTargetStatus
		ok   bool
	}{
		{"same status", sqlcdb.RunTargetStatusQueued, sqlcdb.RunTargetStatusQueued, true},
		{"queued->provisioning", sqlcdb.RunTargetStatusQueued, sqlcdb.RunTargetStatusProvisioning, true},
		{"provisioning->awaiting_agent", sqlcdb.RunTargetStatusProvisioning, sqlcdb.RunTargetStatusAwaitingAgent, true},
		{"awaiting->running", sqlcdb.RunTargetStatusAwaitingAgent, sqlcdb.RunTargetStatusRunning, true},
		{"running->passed", sqlcdb.RunTargetStatusRunning, sqlcdb.RunTargetStatusPassed, true},
		{"running->teardown", sqlcdb.RunTargetStatusRunning, sqlcdb.RunTargetStatusTeardown, true},
		{"teardown->terminated", sqlcdb.RunTargetStatusTeardown, sqlcdb.RunTargetStatusTerminated, true},
		{"passed->queued illegal", sqlcdb.RunTargetStatusPassed, sqlcdb.RunTargetStatusQueued, false},
		{"terminated->running illegal", sqlcdb.RunTargetStatusTerminated, sqlcdb.RunTargetStatusRunning, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransitionTarget(tc.from, tc.to); got != tc.ok {
				t.Fatalf("expected %v got %v for %s -> %s", tc.ok, got, tc.from, tc.to)
			}
		})
	}
}