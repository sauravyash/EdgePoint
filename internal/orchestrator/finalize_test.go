package orchestrator

import (
	"testing"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
)

func TestAggregateFromTargetsTable(t *testing.T) {
	cases := []struct {
		name    string
		targets []sqlcdb.RunTarget
		want    sqlcdb.RunStatus
		wantErr bool
	}{
		{"all passed", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusPassed}, {Status: sqlcdb.RunTargetStatusPassed}}, sqlcdb.RunStatusPassed, false},
		{"all failed", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusFailed}, {Status: sqlcdb.RunTargetStatusFailed}}, sqlcdb.RunStatusFailed, false},
		{"all canceled", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusCanceled}, {Status: sqlcdb.RunTargetStatusCanceled}}, sqlcdb.RunStatusCanceled, false},
		{"timed out precedence", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusTimedOut}, {Status: sqlcdb.RunTargetStatusFailed}}, sqlcdb.RunStatusTimedOut, false},
		{"mixed pass/fail", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusPassed}, {Status: sqlcdb.RunTargetStatusFailed}}, sqlcdb.RunStatusPartialFailure, false},
		{"mixed pass/cancel", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusPassed}, {Status: sqlcdb.RunTargetStatusCanceled}}, sqlcdb.RunStatusPartialFailure, false},
		{"running not ready", []sqlcdb.RunTarget{{Status: sqlcdb.RunTargetStatusRunning}}, "", true},
		{"empty not ready", []sqlcdb.RunTarget{}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AggregateFromTargets(tc.targets)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if got != tc.want {
				t.Fatalf("want %s got %s", tc.want, got)
			}
		})
	}
}