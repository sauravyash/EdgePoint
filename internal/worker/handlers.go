package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/domain"
	"github.com/edgepoint/edgepoint/internal/observability"
	"github.com/edgepoint/edgepoint/internal/orchestrator"
	"github.com/edgepoint/edgepoint/internal/queue"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

type Handler struct {
	Q *sqlcdb.Queries
}

func NewHandler(q *sqlcdb.Queries) *Handler {
	return &Handler{Q: q}
}

func (h *Handler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	switch t.Type() {
	case queue.TypeProvisionRunTarget:
		return h.handleProvision(ctx, t)
	case queue.TypeFinalizeRun:
		return h.handleFinalize(ctx, t)
	case queue.TypeCancelRun:
		return h.handleCancel(ctx, t)
	default:
		return fmt.Errorf("unknown task %s", t.Type())
	}
}

func (h *Handler) handleProvision(ctx context.Context, t *asynq.Task) error {
	var p queue.ProvisionRunTargetPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	rtID := util.UUIDToPG(p.RunTargetID)
	rt, err := h.Q.GetRunTargetByID(ctx, rtID)
	if err != nil {
		return err
	}
	if rt.Status != sqlcdb.RunTargetStatusQueued {
		return nil
	}
	run, err := h.Q.GetRunByID(ctx, rt.RunID)
	if err != nil {
		return err
	}
	if !domain.CanTransitionTarget(rt.Status, sqlcdb.RunTargetStatusProvisioning) {
		return nil
	}
	if _, err := h.Q.UpdateRunTargetStatus(ctx, sqlcdb.UpdateRunTargetStatusParams{
		ID: rtID, Status: sqlcdb.RunTargetStatusProvisioning, Column3: true, Column4: false,
		ErrorMessage: rt.ErrorMessage,
	}); err != nil {
		return err
	}
	if run.Status == sqlcdb.RunStatusQueued && domain.CanTransitionRun(run.Status, sqlcdb.RunStatusProvisioning) {
		if _, err := h.Q.UpdateRunStatus(ctx, sqlcdb.UpdateRunStatusParams{
			ID: run.ID, Status: sqlcdb.RunStatusProvisioning, Column3: true, Column4: false,
		}); err != nil {
			return err
		}
		observability.RunTransitions.WithLabelValues(string(sqlcdb.RunStatusProvisioning)).Inc()
	}
	observability.TargetTransitions.WithLabelValues(string(sqlcdb.RunTargetStatusProvisioning)).Inc()

	ref := "mock-" + uuid.NewString()
	if _, err := h.Q.CreateExecution(ctx, sqlcdb.CreateExecutionParams{
		RunTargetID: rtID,
		ProviderRef: ref,
		Status:      sqlcdb.ExecutionStatusAwaitingAgent,
		JobPayload:  run.Spec,
	}); err != nil {
		return err
	}
	if !domain.CanTransitionTarget(sqlcdb.RunTargetStatusProvisioning, sqlcdb.RunTargetStatusAwaitingAgent) {
		return errors.New("illegal target transition")
	}
	if _, err := h.Q.UpdateRunTargetStatus(ctx, sqlcdb.UpdateRunTargetStatusParams{
		ID: rtID, Status: sqlcdb.RunTargetStatusAwaitingAgent, Column3: false, Column4: false,
		ErrorMessage: rt.ErrorMessage,
	}); err != nil {
		return err
	}
	observability.TargetTransitions.WithLabelValues(string(sqlcdb.RunTargetStatusAwaitingAgent)).Inc()
	if rt.CreatedAt.Valid {
		observability.ProvisioningLatency.Observe(time.Since(rt.CreatedAt.Time).Seconds())
	}
	return nil
}

func (h *Handler) handleFinalize(ctx context.Context, t *asynq.Task) error {
	var p queue.FinalizeRunPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	err := orchestrator.FinalizeRun(ctx, h.Q, util.UUIDToPG(p.RunID))
	if errors.Is(err, orchestrator.ErrFinalizeNotReady) {
		return err
	}
	return err
}

func (h *Handler) handleCancel(ctx context.Context, t *asynq.Task) error {
	var p queue.CancelRunPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	return orchestrator.CancelRun(ctx, h.Q, util.UUIDToPG(p.RunID))
}
