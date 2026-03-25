package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/edgepoint/edgepoint/internal/auth"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/domain"
	"github.com/edgepoint/edgepoint/internal/orchestrator"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Server struct {
	q    *sqlcdb.Queries
	deps Deps
}

// New returns the HTTP API router (v1 + health).
func New(deps Deps) http.Handler {
	s := &Server{q: deps.Q, deps: deps}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Logger)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/v1", func(v1 chi.Router) {
		v1.Group(func(pub chi.Router) {
			pub.Use(s.apiKeyAuth)
			pub.Post("/runs", s.createRun)
			pub.Get("/runs", s.listRuns)
			pub.Get("/runs/{id}", s.getRun)
			pub.Post("/runs/{id}/cancel", s.cancelRun)
			pub.Get("/runs/{id}/events", s.listRunEvents)
			pub.Get("/runs/{id}/logs", s.listRunLogs)
			pub.Get("/runs/{id}/artifacts", s.listArtifacts)
			pub.Get("/providers", s.listProviders)
			pub.Get("/regions", s.listRegions)
			pub.Post("/api-keys", s.createAPIKey)
			pub.Get("/api-keys", s.listAPIKeys)
		})

		v1.Post("/agent/register", s.agentRegister)
		v1.Post("/agent/{execution_id}/heartbeat", s.agentHeartbeat)
		v1.Get("/agent/{execution_id}/job", s.agentJob)
		v1.Post("/agent/{execution_id}/logs", s.agentLogs)
		v1.Post("/agent/{execution_id}/artifacts", s.agentArtifacts)
		v1.Post("/agent/{execution_id}/status", s.agentStatus)
		v1.Post("/agent/{execution_id}/complete", s.agentComplete)
	})
	return r
}

type ctxKey string

const apiKeyCtxKey ctxKey = "api_key"

func (s *Server) apiKeyAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		if len(authz) < 8 || authz[:7] != "Bearer " {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		k, err := auth.VerifyAPIKey(r.Context(), s.q, authz[7:])
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), apiKeyCtxKey, k)))
	})
}

func (s *Server) projectIDFromCtx(ctx context.Context) (pgtype.UUID, bool) {
	if v, ok := ctx.Value(apiKeyCtxKey).(sqlcdb.ApiKey); ok {
		return v.ProjectID, true
	}
	if s.deps.DefaultProjectID != "" {
		id, err := util.ParsePGUUID(s.deps.DefaultProjectID)
		if err == nil {
			return id, true
		}
	}
	return pgtype.UUID{}, false
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	var req struct{ Name string `json:"name"` }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	keyID := uuid.New()
	plain, prefix, hash, err := auth.NewAPIKeyToken(keyID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	row, err := s.q.CreateAPIKeyWithID(r.Context(), sqlcdb.CreateAPIKeyWithIDParams{
		ID: util.UUIDToPG(keyID), ProjectID: projectID, Name: req.Name, KeyPrefix: prefix, KeyHash: hash,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": util.PGToUUID(row.ID), "name": row.Name, "key": plain, "prefix": row.KeyPrefix})
}

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	rows, err := s.q.ListAPIKeysByProject(r.Context(), projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) listProviders(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListProviders(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) listRegions(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListRegions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) createRun(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	var req struct {
		JobType  string         `json:"job_type"`
		Spec     map[string]any `json:"spec"`
		Regions  []string       `json:"regions"`
		TimeoutS int32          `json:"timeout_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobType == "" || len(req.Regions) == 0 {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if req.TimeoutS <= 0 {
		req.TimeoutS = 1800
	}
	spec, _ := json.Marshal(req.Spec)
	run, err := s.q.CreateRun(r.Context(), sqlcdb.CreateRunParams{
		ProjectID: projectID, Status: sqlcdb.RunStatusQueued, JobType: req.JobType, Spec: spec, TimeoutSeconds: req.TimeoutS,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var created []sqlcdb.RunTarget
	for _, rg := range req.Regions {
		region, err := s.q.GetRegionBySlugGlobal(r.Context(), rg)
		if err != nil {
			http.Error(w, fmt.Sprintf("unknown region: %s", rg), http.StatusBadRequest)
			return
		}
		tgt, err := s.q.CreateRunTarget(r.Context(), sqlcdb.CreateRunTargetParams{
			RunID: run.ID, RegionID: region.ID, Status: sqlcdb.RunTargetStatusQueued,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		created = append(created, tgt)
		s.enqueueProvision(r.Context(), util.PGToUUID(tgt.ID))
	}
	_, _ = s.q.InsertRunEvent(r.Context(), sqlcdb.InsertRunEventParams{RunID: run.ID, EventType: "run_created", Payload: []byte(`{"source":"api"}`)})
	writeJSON(w, http.StatusCreated, map[string]any{"run": run, "targets": created})
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	limit := int32(20)
	offset := int32(0)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = int32(n)
		}
	}
	rows, err := s.q.ListRunsByProject(r.Context(), sqlcdb.ListRunsByProjectParams{ProjectID: projectID, Limit: limit, Offset: offset})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	id, err := util.ParsePGUUID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	run, err := s.q.GetRunByIDForProject(r.Context(), sqlcdb.GetRunByIDForProjectParams{ID: id, ProjectID: projectID})
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	targets, _ := s.q.ListRunTargetsByRun(r.Context(), id)
	writeJSON(w, http.StatusOK, map[string]any{"run": run, "targets": targets})
}

func (s *Server) cancelRun(w http.ResponseWriter, r *http.Request) {
	id, err := util.ParsePGUUID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	projectID, ok := s.projectIDFromCtx(r.Context())
	if !ok {
		http.Error(w, "missing project context", http.StatusBadRequest)
		return
	}
	if _, err := s.q.GetRunByIDForProject(r.Context(), sqlcdb.GetRunByIDForProjectParams{ID: id, ProjectID: projectID}); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	run, err := s.q.GetRunByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !domain.CanTransitionRun(run.Status, sqlcdb.RunStatusCanceled) {
		http.Error(w, "illegal transition", http.StatusConflict)
		return
	}
	if err := orchestrator.CancelRun(r.Context(), s.q, id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	updated, err := s.q.GetRunByID(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = s.q.InsertRunEvent(r.Context(), sqlcdb.InsertRunEventParams{RunID: id, EventType: "run_canceled", Payload: []byte(`{}`)})
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) listRunEvents(w http.ResponseWriter, r *http.Request) {
	id, err := util.ParsePGUUID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.ensureRunInProject(r.Context(), id); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	rows, err := s.q.ListRunEvents(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) listRunLogs(w http.ResponseWriter, r *http.Request) {
	id, err := util.ParsePGUUID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.ensureRunInProject(r.Context(), id); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	after := int64(0)
	if v := r.URL.Query().Get("after_seq"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			after = n
		}
	}
	limit := int32(500)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	rows, err := s.q.ListLogChunksForRun(r.Context(), sqlcdb.ListLogChunksForRunParams{RunID: id, Seq: after, Limit: limit})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) listArtifacts(w http.ResponseWriter, r *http.Request) {
	id, err := util.ParsePGUUID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if _, err := s.ensureRunInProject(r.Context(), id); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	rows, err := s.q.ListArtifactsForRun(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) ensureRunInProject(ctx context.Context, runID pgtype.UUID) (sqlcdb.Run, error) {
	projectID, ok := s.projectIDFromCtx(ctx)
	if !ok {
		return sqlcdb.Run{}, fmt.Errorf("no project")
	}
	return s.q.GetRunByIDForProject(ctx, sqlcdb.GetRunByIDForProjectParams{ID: runID, ProjectID: projectID})
}
