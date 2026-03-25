//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/queue"
	"github.com/edgepoint/edgepoint/internal/testutil"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/edgepoint/edgepoint/internal/worker"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

func TestWorkerProvisionAndFinalize(t *testing.T) {
	testutil.RequireDocker(t)
	dsn, done := testutil.StartPostgres(t)
	defer done()
	testutil.Migrate(t, dsn)
	pool := testutil.NewPool(t, dsn)
	q := sqlcdb.New(pool)
	seed := testutil.SeedCore(t, q)

	run, err := q.CreateRun(context.Background(), sqlcdb.CreateRunParams{
		ProjectID:      util.UUIDToPG(seed.ProjectID),
		Status:         sqlcdb.RunStatusQueued,
		JobType:        "shell",
		Spec:           []byte(`{"command":["sh","-c","echo hi"]}`),
		TimeoutSeconds: 120,
	})
	if err != nil {
		t.Fatal(err)
	}
	region, err := q.GetRegionBySlugGlobal(context.Background(), seed.RegionA)
	if err != nil {
		t.Fatal(err)
	}
	tgt, err := q.CreateRunTarget(context.Background(), sqlcdb.CreateRunTargetParams{RunID: run.ID, RegionID: region.ID, Status: sqlcdb.RunTargetStatusQueued})
	if err != nil {
		t.Fatal(err)
	}

	h := worker.NewHandler(q)
	task, err := queue.NewProvisionRunTargetTask(util.PGToUUID(tgt.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.ProcessTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	if err := h.ProcessTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}

	ex, err := q.GetExecutionByRunTargetID(context.Background(), tgt.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ex.Status != sqlcdb.ExecutionStatusAwaitingAgent {
		t.Fatalf("want awaiting_agent got %s", ex.Status)
	}

	_, err = q.UpdateRunTargetStatus(context.Background(), sqlcdb.UpdateRunTargetStatusParams{ID: tgt.ID, Status: sqlcdb.RunTargetStatusPassed, Column3: false, Column4: true, ErrorMessage: tgt.ErrorMessage})
	if err != nil {
		t.Fatal(err)
	}
	_, err = q.UpdateExecutionStatus(context.Background(), sqlcdb.UpdateExecutionStatusParams{ID: ex.ID, Status: sqlcdb.ExecutionStatusSucceeded})
	if err != nil {
		t.Fatal(err)
	}

	finalizeRunViaWorker(t, q, util.PGToUUID(run.ID).String())
	updated, err := q.GetRunByID(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != sqlcdb.RunStatusPassed {
		t.Fatalf("want passed got %s", updated.Status)
	}
}

func TestWorkerFinalizeNotReady(t *testing.T) {
	testutil.RequireDocker(t)
	dsn, done := testutil.StartPostgres(t)
	defer done()
	testutil.Migrate(t, dsn)
	pool := testutil.NewPool(t, dsn)
	q := sqlcdb.New(pool)
	seed := testutil.SeedCore(t, q)

	run, _ := q.CreateRun(context.Background(), sqlcdb.CreateRunParams{ProjectID: util.UUIDToPG(seed.ProjectID), Status: sqlcdb.RunStatusProvisioning, JobType: "shell", Spec: []byte(`{}`), TimeoutSeconds: 100})
	region, _ := q.GetRegionBySlugGlobal(context.Background(), seed.RegionA)
	tgt, _ := q.CreateRunTarget(context.Background(), sqlcdb.CreateRunTargetParams{RunID: run.ID, RegionID: region.ID, Status: sqlcdb.RunTargetStatusRunning})
	_, _ = q.CreateExecution(context.Background(), sqlcdb.CreateExecutionParams{RunTargetID: tgt.ID, ProviderRef: "mock-x", Status: sqlcdb.ExecutionStatusRunning, JobPayload: []byte(`{}`)})

	h := worker.NewHandler(q)
	p, _ := json.Marshal(queue.FinalizeRunPayload{RunID: util.PGToUUID(run.ID)})
	task := asynq.NewTask(queue.TypeFinalizeRun, p)
	if err := h.ProcessTask(context.Background(), task); err == nil {
		t.Fatal("expected finalize not ready error")
	}
}

func provisionTargetViaWorker(t *testing.T, q *sqlcdb.Queries, targetID string) {
	t.Helper()
	h := worker.NewHandler(q)
	id, err := uuid.Parse(targetID)
	if err != nil {
		t.Fatal(err)
	}
	task, err := queue.NewProvisionRunTargetTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.ProcessTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}
}

func finalizeRunViaWorker(t *testing.T, q *sqlcdb.Queries, runID string) {
	t.Helper()
	h := worker.NewHandler(q)
	rid, err := uuid.Parse(runID)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(queue.FinalizeRunPayload{RunID: rid})
	task := asynq.NewTask(queue.TypeFinalizeRun, payload)
	if err := h.ProcessTask(context.Background(), task); err != nil {
		t.Fatal(err)
	}
}
