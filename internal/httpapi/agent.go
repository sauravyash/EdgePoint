package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/edgepoint/edgepoint/internal/auth"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/domain"
	"github.com/edgepoint/edgepoint/internal/observability"
	"github.com/edgepoint/edgepoint/internal/queue"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Server) agentRegister(w http.ResponseWriter, r *http.Request) {
	if s.deps.BootstrapToken == "" {
		http.Error(w, "bootstrap disabled", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		BootstrapToken string `json:"bootstrap_token"`
		RegionSlug     string `json:"region_slug"`
		Hostname       string `json:"hostname"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RegionSlug == "" {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if req.BootstrapToken != s.deps.BootstrapToken {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	secret, hash, err := auth.NewAgentSecret()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ex, err := s.q.ClaimAwaitingExecution(r.Context(), sqlcdb.ClaimAwaitingExecutionParams{
		Slug: req.RegionSlug,
		AgentTokenHash: pgtype.Text{String: hash, Valid: true},
		AgentHostname:  pgtype.Text{String: req.Hostname, Valid: req.Hostname != ""},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "no awaiting execution", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	execUUID := util.PGToUUID(ex.ID)
	token := auth.AgentTokenPlain(execUUID, secret)
	writeJSON(w, http.StatusOK, map[string]any{
		"execution_id": execUUID.String(),
		"agent_token":  token,
	})
}

func (s *Server) agentBearer(execID uuid.UUID, r *http.Request) (sqlcdb.Execution, error) {
	authz := r.Header.Get("Authorization")
	if len(authz) < 8 || authz[:7] != "Bearer " {
		return sqlcdb.Execution{}, errors.New("unauthorized")
	}
	return auth.VerifyAgent(r.Context(), s.q, execID, authz[7:])
}

func (s *Server) agentHeartbeat(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.agentBearer(execID, r); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := s.q.UpdateExecutionHeartbeat(r.Context(), util.UUIDToPG(execID)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) agentJob(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	ex, err := s.agentBearer(execID, r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if ex.Status == sqlcdb.ExecutionStatusAwaitingAgent {
		if _, err := s.q.UpdateExecutionStatus(r.Context(), sqlcdb.UpdateExecutionStatusParams{
			ID: ex.ID, Status: sqlcdb.ExecutionStatusRunning,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		rt, err := s.q.GetRunTargetByID(r.Context(), ex.RunTargetID)
		if err == nil && domain.CanTransitionTarget(rt.Status, sqlcdb.RunTargetStatusRunning) {
			if _, err := s.q.UpdateRunTargetStatus(r.Context(), sqlcdb.UpdateRunTargetStatusParams{
				ID: rt.ID, Status: sqlcdb.RunTargetStatusRunning, Column3: true, Column4: false,
				ErrorMessage: rt.ErrorMessage,
			}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			run, err := s.q.GetRunByID(r.Context(), rt.RunID)
			if err == nil && domain.CanTransitionRun(run.Status, sqlcdb.RunStatusRunning) {
				if _, err := s.q.UpdateRunStatus(r.Context(), sqlcdb.UpdateRunStatusParams{
					ID: run.ID, Status: sqlcdb.RunStatusRunning, Column3: true, Column4: false,
				}); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				observability.RunTransitions.WithLabelValues(string(sqlcdb.RunStatusRunning)).Inc()
			}
		}
		ex, _ = s.q.GetExecutionByID(r.Context(), util.UUIDToPG(execID))
	}
	var payload any
	if len(ex.JobPayload) > 0 {
		_ = json.Unmarshal(ex.JobPayload, &payload)
	}
	runID, _ := s.q.GetRunIDForExecution(r.Context(), ex.ID)
	run, _ := s.q.GetRunByID(r.Context(), runID)
	writeJSON(w, http.StatusOK, map[string]any{
		"execution_id": execID.String(),
		"job_type":     run.JobType,
		"spec":         payload,
	})
}

func (s *Server) agentLogs(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.agentBearer(execID, r); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		Chunks []struct {
			Seq     int64  `json:"seq"`
			Stream  string `json:"stream"`
			Content string `json:"content"`
		} `json:"chunks"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	exPG := util.UUIDToPG(execID)
	for _, c := range req.Chunks {
		if c.Stream != "stdout" && c.Stream != "stderr" {
			continue
		}
		if len(c.Content) > 65536 {
			c.Content = c.Content[:65536]
		}
		if _, err := s.q.InsertLogChunk(r.Context(), sqlcdb.InsertLogChunkParams{
			ExecutionID: exPG,
			Seq:         c.Seq,
			Stream:      c.Stream,
			Content:     c.Content,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) agentArtifacts(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	ex, err := s.agentBearer(execID, r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if s.deps.Store == nil {
		http.Error(w, "artifact storage not configured", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Name        string `json:"name"`
		ContentType string `json:"content_type"`
		SizeBytes   int64  `json:"size_bytes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if req.ContentType == "" {
		req.ContentType = "application/octet-stream"
	}
	runID, err := s.q.GetRunIDForExecution(r.Context(), ex.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	key := "runs/" + util.PGToUUID(runID).String() + "/exec/" + execID.String() + "/" + req.Name
	putURL, err := s.deps.Store.PresignPut(r.Context(), key, req.ContentType, 15*time.Minute)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	row, err := s.q.InsertArtifact(r.Context(), sqlcdb.InsertArtifactParams{
		ExecutionID: ex.ID,
		Name:        req.Name,
		S3Key:       key,
		SizeBytes:   req.SizeBytes,
		ContentType: req.ContentType,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	observability.ArtifactUploads.Inc()
	writeJSON(w, http.StatusOK, map[string]any{
		"artifact_id": util.PGToUUID(row.ID).String(),
		"s3_key":      key,
		"upload_url":  putURL,
	})
}

func (s *Server) agentStatus(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.agentBearer(execID, r); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) agentComplete(w http.ResponseWriter, r *http.Request) {
	execID, err := uuid.Parse(chi.URLParam(r, "execution_id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	ex, err := s.agentBearer(execID, r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if ex.Status != sqlcdb.ExecutionStatusRunning {
		http.Error(w, "execution not running", http.StatusConflict)
		return
	}
	var req struct {
		ExitCode *int32 `json:"exit_code"`
		ProbeOK  *bool  `json:"probe_ok"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	runID, err := s.q.GetRunIDForExecution(r.Context(), ex.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	run, err := s.q.GetRunByID(r.Context(), runID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rt, err := s.q.GetRunTargetByID(r.Context(), ex.RunTargetID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var execSt sqlcdb.ExecutionStatus
	var targetSt sqlcdb.RunTargetStatus
	ok := false
	switch run.JobType {
	case "http_probe":
		if req.ProbeOK != nil {
			ok = *req.ProbeOK
		}
	case "shell":
		if req.ExitCode != nil {
			ok = *req.ExitCode == 0
		}
	default:
		if req.ExitCode != nil {
			ok = *req.ExitCode == 0
		} else if req.ProbeOK != nil {
			ok = *req.ProbeOK
		}
	}
	if ok {
		execSt = sqlcdb.ExecutionStatusSucceeded
		targetSt = sqlcdb.RunTargetStatusPassed
	} else {
		execSt = sqlcdb.ExecutionStatusFailed
		targetSt = sqlcdb.RunTargetStatusFailed
	}
	exitVal := pgtype.Int4{Valid: false}
	if req.ExitCode != nil {
		exitVal = pgtype.Int4{Int32: *req.ExitCode, Valid: true}
	}
	probeVal := pgtype.Bool{Valid: false}
	if req.ProbeOK != nil {
		probeVal = pgtype.Bool{Bool: *req.ProbeOK, Valid: true}
	}
	if _, err := s.q.UpdateExecutionComplete(r.Context(), sqlcdb.UpdateExecutionCompleteParams{
		ID: ex.ID, Status: execSt, ExitCode: exitVal, ProbeOk: probeVal,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if domain.CanTransitionTarget(rt.Status, targetSt) {
		if _, err := s.q.UpdateRunTargetStatus(r.Context(), sqlcdb.UpdateRunTargetStatusParams{
			ID: rt.ID, Status: targetSt, Column3: false, Column4: true,
			ErrorMessage: rt.ErrorMessage,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	s.enqueueFinalize(r.Context(), util.PGToUUID(runID))
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) enqueueFinalize(ctx context.Context, runID uuid.UUID) {
	if s.deps.Asynq == nil {
		return
	}
	t, err := queue.NewFinalizeRunTask(runID)
	if err != nil {
		return
	}
	opts := []asynq.Option{asynq.MaxRetry(10), asynq.ProcessIn(500 * time.Millisecond)}
	_, _ = s.deps.Asynq.Enqueue(t, opts...)
}

func (s *Server) enqueueProvision(ctx context.Context, runTargetID uuid.UUID) {
	if s.deps.Asynq == nil {
		return
	}
	t, err := queue.NewProvisionRunTargetTask(runTargetID)
	if err != nil {
		return
	}
	_, _ = s.deps.Asynq.Enqueue(t)
}
