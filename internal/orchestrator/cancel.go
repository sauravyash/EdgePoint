package orchestrator

import (
	"context"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/domain"
	"github.com/jackc/pgx/v5/pgtype"
)

// CancelRun marks run and targets canceled and stops executions (best-effort).
func CancelRun(ctx context.Context, q *sqlcdb.Queries, runID pgtype.UUID) error {
	run, err := q.GetRunByID(ctx, runID)
	if err != nil {
		return err
	}
	if domain.CanTransitionRun(run.Status, sqlcdb.RunStatusCanceled) {
		if _, err := q.UpdateRunStatus(ctx, sqlcdb.UpdateRunStatusParams{
			ID: runID, Status: sqlcdb.RunStatusCanceled, Column3: false, Column4: true,
		}); err != nil {
			return err
		}
	}
	targets, err := q.ListRunTargetsByRun(ctx, runID)
	if err != nil {
		return err
	}
	for _, rt := range targets {
		if domain.CanTransitionTarget(rt.Status, sqlcdb.RunTargetStatusCanceled) {
			if _, err := q.UpdateRunTargetStatus(ctx, sqlcdb.UpdateRunTargetStatusParams{
				ID: rt.ID, Status: sqlcdb.RunTargetStatusCanceled, Column3: false, Column4: true,
				ErrorMessage: rt.ErrorMessage,
			}); err != nil {
				return err
			}
		}
		ex, err := q.GetExecutionByRunTargetID(ctx, rt.ID)
		if err == nil && ex.Status != sqlcdb.ExecutionStatusTerminated {
			_, _ = q.UpdateExecutionStatus(ctx, sqlcdb.UpdateExecutionStatusParams{
				ID: ex.ID, Status: sqlcdb.ExecutionStatusCanceled,
			})
		}
	}
	return nil
}
