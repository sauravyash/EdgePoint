package orchestrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrFinalizeNotReady = errors.New("run targets not in final states yet")

// AggregateFromTargets computes terminal run status when every target is passed, failed, canceled, or timed_out.
func AggregateFromTargets(targets []sqlcdb.RunTarget) (sqlcdb.RunStatus, error) {
	if len(targets) == 0 {
		return "", fmt.Errorf("no targets")
	}
	var passed, failed, canceled, timedOut int
	for _, t := range targets {
		switch t.Status {
		case sqlcdb.RunTargetStatusQueued, sqlcdb.RunTargetStatusProvisioning,
			sqlcdb.RunTargetStatusAwaitingAgent, sqlcdb.RunTargetStatusRunning,
			sqlcdb.RunTargetStatusTeardown, sqlcdb.RunTargetStatusTerminated:
			return "", ErrFinalizeNotReady
		case sqlcdb.RunTargetStatusPassed:
			passed++
		case sqlcdb.RunTargetStatusFailed:
			failed++
		case sqlcdb.RunTargetStatusCanceled:
			canceled++
		case sqlcdb.RunTargetStatusTimedOut:
			timedOut++
		default:
			return "", fmt.Errorf("unknown target status %s", t.Status)
		}
	}
	if canceled == len(targets) {
		return sqlcdb.RunStatusCanceled, nil
	}
	if timedOut > 0 {
		return sqlcdb.RunStatusTimedOut, nil
	}
	if failed > 0 && passed > 0 {
		return sqlcdb.RunStatusPartialFailure, nil
	}
	if failed > 0 {
		return sqlcdb.RunStatusFailed, nil
	}
	if passed == len(targets) {
		return sqlcdb.RunStatusPassed, nil
	}
	if canceled > 0 {
		if passed > 0 || failed > 0 {
			return sqlcdb.RunStatusPartialFailure, nil
		}
		return sqlcdb.RunStatusCanceled, nil
	}
	return "", fmt.Errorf("unable to aggregate")
}

// FinalizeRun sets run terminal status from target outcomes, then moves executions/targets through teardown to terminated.
func FinalizeRun(ctx context.Context, q *sqlcdb.Queries, runID pgtype.UUID) error {
	targets, err := q.ListRunTargetsByRun(ctx, runID)
	if err != nil {
		return err
	}
	run, err := q.GetRunByID(ctx, runID)
	if err != nil {
		return err
	}
	if isRunTerminal(run.Status) {
		return nil
	}
	next, err := AggregateFromTargets(targets)
	if errors.Is(err, ErrFinalizeNotReady) {
		return err
	}
	if err != nil {
		return err
	}
	if !domain.CanTransitionRun(run.Status, next) {
		return fmt.Errorf("illegal run transition %s -> %s", run.Status, next)
	}
	if _, err := q.UpdateRunStatus(ctx, sqlcdb.UpdateRunStatusParams{
		ID: runID, Status: next, Column3: false, Column4: true,
	}); err != nil {
		return err
	}
	for _, rt := range targets {
		ex, err := q.GetExecutionByRunTargetID(ctx, rt.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return err
		}
		if ex.Status == sqlcdb.ExecutionStatusTerminated {
			continue
		}
		if ex.Status != sqlcdb.ExecutionStatusTeardown {
			if _, err := q.UpdateExecutionStatus(ctx, sqlcdb.UpdateExecutionStatusParams{
				ID: ex.ID, Status: sqlcdb.ExecutionStatusTeardown,
			}); err != nil {
				return err
			}
		}
		if _, err := q.UpdateExecutionStatus(ctx, sqlcdb.UpdateExecutionStatusParams{
			ID: ex.ID, Status: sqlcdb.ExecutionStatusTerminated,
		}); err != nil {
			return err
		}
		if rt.Status == sqlcdb.RunTargetStatusTerminated {
			continue
		}
		if domain.CanTransitionTarget(rt.Status, sqlcdb.RunTargetStatusTeardown) {
			if _, err := q.UpdateRunTargetStatus(ctx, sqlcdb.UpdateRunTargetStatusParams{
				ID: rt.ID, Status: sqlcdb.RunTargetStatusTeardown, Column3: false, Column4: false,
				ErrorMessage: rt.ErrorMessage,
			}); err != nil {
				return err
			}
		}
		if _, err := q.UpdateRunTargetStatus(ctx, sqlcdb.UpdateRunTargetStatusParams{
			ID: rt.ID, Status: sqlcdb.RunTargetStatusTerminated, Column3: false, Column4: true,
			ErrorMessage: rt.ErrorMessage,
		}); err != nil {
			return err
		}
	}
	return nil
}

func isRunTerminal(st sqlcdb.RunStatus) bool {
	switch st {
	case sqlcdb.RunStatusPassed, sqlcdb.RunStatusFailed, sqlcdb.RunStatusTimedOut,
		sqlcdb.RunStatusCanceled, sqlcdb.RunStatusPartialFailure:
		return true
	default:
		return false
	}
}

// IsRunTerminal reports whether the run status is terminal (including canceled).
func IsRunTerminal(st sqlcdb.RunStatus) bool { return isRunTerminal(st) }
