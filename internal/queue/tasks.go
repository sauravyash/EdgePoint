package queue

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const (
	TypeProvisionRunTarget = "run_target:provision"
	TypeFinalizeRun        = "run:finalize"
	TypeCancelRun          = "run:cancel"
)

type ProvisionRunTargetPayload struct {
	RunTargetID uuid.UUID `json:"run_target_id"`
}

type FinalizeRunPayload struct {
	RunID uuid.UUID `json:"run_id"`
}

type CancelRunPayload struct {
	RunID uuid.UUID `json:"run_id"`
}

func NewProvisionRunTargetTask(id uuid.UUID) (*asynq.Task, error) {
	b, err := json.Marshal(ProvisionRunTargetPayload{RunTargetID: id})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeProvisionRunTarget, b), nil
}

func NewFinalizeRunTask(id uuid.UUID) (*asynq.Task, error) {
	b, err := json.Marshal(FinalizeRunPayload{RunID: id})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeFinalizeRun, b), nil
}

func NewCancelRunTask(id uuid.UUID) (*asynq.Task, error) {
	b, err := json.Marshal(CancelRunPayload{RunID: id})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeCancelRun, b), nil
}
