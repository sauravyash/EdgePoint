package queue

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestProvisionTaskPayload(t *testing.T) {
	id := uuid.New()
	task, err := NewProvisionRunTargetTask(id)
	if err != nil {
		t.Fatalf("new task: %v", err)
	}
	if task.Type() != TypeProvisionRunTarget {
		t.Fatalf("unexpected type: %s", task.Type())
	}
	var p ProvisionRunTargetPayload
	if err := json.Unmarshal(task.Payload(), &p); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if p.RunTargetID != id {
		t.Fatalf("id mismatch")
	}
}

func TestFinalizeAndCancelTaskPayloads(t *testing.T) {
	id := uuid.New()
	ft, err := NewFinalizeRunTask(id)
	if err != nil {
		t.Fatalf("finalize task: %v", err)
	}
	ct, err := NewCancelRunTask(id)
	if err != nil {
		t.Fatalf("cancel task: %v", err)
	}
	var fp FinalizeRunPayload
	if err := json.Unmarshal(ft.Payload(), &fp); err != nil || fp.RunID != id {
		t.Fatalf("finalize payload bad: %v", err)
	}
	var cp CancelRunPayload
	if err := json.Unmarshal(ct.Payload(), &cp); err != nil || cp.RunID != id {
		t.Fatalf("cancel payload bad: %v", err)
	}
}