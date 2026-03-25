//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/httpapi"
	"github.com/edgepoint/edgepoint/internal/testutil"
)

func TestAPIAuthAndCRUDFlow(t *testing.T) {
	testutil.RequireDocker(t)
	dsn, done := testutil.StartPostgres(t)
	defer done()
	testutil.Migrate(t, dsn)
	pool := testutil.NewPool(t, dsn)
	q := sqlcdb.New(pool)
	seed := testutil.SeedCore(t, q)

	srv := httptest.NewServer(httpapi.New(httpapi.Deps{
		Q:                q,
		DefaultProjectID: seed.ProjectID.String(),
		BootstrapToken:   "test-bootstrap",
	}))
	defer srv.Close()

	if r := rawReq(t, srv, http.MethodGet, "/v1/runs", "", nil); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", r.StatusCode)
	}

	r := reqJSON(t, srv, seed.APIKey, http.MethodPost, "/v1/runs", map[string]any{
		"job_type": "http_probe",
		"spec":     map[string]any{"url": "https://example.com"},
		"regions":  []string{"missing"},
	})
	if r.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad region should 400, got %d", r.StatusCode)
	}

	r = reqJSON(t, srv, seed.APIKey, http.MethodPost, "/v1/runs", map[string]any{
		"job_type": "http_probe",
		"spec": map[string]any{
			"method":          "GET",
			"url":             "https://example.com",
			"expected_status": 200,
		},
		"regions": []string{seed.RegionA},
	})
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("create run should 201, got %d", r.StatusCode)
	}
	var created map[string]any
	decode(t, r, &created)
	runID := mustMapString(t, mustMap(t, created, "run"), "id")

	for _, tc := range []struct {
		name   string
		method string
		path   string
		code   int
	}{
		{"list runs", http.MethodGet, "/v1/runs", http.StatusOK},
		{"get run", http.MethodGet, "/v1/runs/" + runID, http.StatusOK},
		{"events", http.MethodGet, "/v1/runs/" + runID + "/events", http.StatusOK},
		{"logs", http.MethodGet, "/v1/runs/" + runID + "/logs", http.StatusOK},
		{"artifacts", http.MethodGet, "/v1/runs/" + runID + "/artifacts", http.StatusOK},
		{"providers", http.MethodGet, "/v1/providers", http.StatusOK},
		{"regions", http.MethodGet, "/v1/regions", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := reqJSON(t, srv, seed.APIKey, tc.method, tc.path, nil)
			if r.StatusCode != tc.code {
				t.Fatalf("expected %d got %d", tc.code, r.StatusCode)
			}
		})
	}

	r = reqJSON(t, srv, seed.APIKey, http.MethodPost, "/v1/api-keys", map[string]any{"name": "new-key"})
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("create api key should 201, got %d", r.StatusCode)
	}
	r = reqJSON(t, srv, seed.APIKey, http.MethodGet, "/v1/api-keys", nil)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("list api keys should 200, got %d", r.StatusCode)
	}

	r = reqJSON(t, srv, seed.APIKey, http.MethodPost, "/v1/runs/"+runID+"/cancel", nil)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("cancel should 200, got %d", r.StatusCode)
	}
}

func TestAgentFlow(t *testing.T) {
	testutil.RequireDocker(t)
	dsn, done := testutil.StartPostgres(t)
	defer done()
	testutil.Migrate(t, dsn)
	pool := testutil.NewPool(t, dsn)
	q := sqlcdb.New(pool)
	seed := testutil.SeedCore(t, q)

	srv := httptest.NewServer(httpapi.New(httpapi.Deps{
		Q:                q,
		DefaultProjectID: seed.ProjectID.String(),
		BootstrapToken:   "test-bootstrap",
	}))
	defer srv.Close()

	r := reqJSON(t, srv, seed.APIKey, http.MethodPost, "/v1/runs", map[string]any{
		"job_type": "shell",
		"spec":     map[string]any{"command": []any{"sh", "-c", "echo hi"}, "timeout": 30},
		"regions":  []string{seed.RegionA},
	})
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("create run should 201, got %d", r.StatusCode)
	}
	var created map[string]any
	decode(t, r, &created)
	targets := mustSlice(t, created, "targets")
	targetID := mustMapString(t, mustMapAny(t, targets[0]), "id")
	provisionTargetViaWorker(t, q, targetID)

	r = reqJSON(t, srv, "", http.MethodPost, "/v1/agent/register", map[string]any{"bootstrap_token": "wrong", "region_slug": seed.RegionA})
	if r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("register wrong bootstrap should 401, got %d", r.StatusCode)
	}

	r = reqJSON(t, srv, "", http.MethodPost, "/v1/agent/register", map[string]any{"bootstrap_token": "test-bootstrap", "region_slug": seed.RegionA, "hostname": "agent-test"})
	if r.StatusCode != http.StatusOK {
		t.Fatalf("register should 200, got %d", r.StatusCode)
	}
	var reg map[string]any
	decode(t, r, &reg)
	execID := mustString(t, reg, "execution_id")
	agentToken := mustString(t, reg, "agent_token")

	r = reqAuth(t, srv, agentToken, http.MethodGet, "/v1/agent/"+execID+"/job", nil)
	if r.StatusCode != http.StatusOK {
		t.Fatalf("job fetch should 200, got %d", r.StatusCode)
	}

	r = reqAuth(t, srv, agentToken, http.MethodPost, "/v1/agent/"+execID+"/logs", map[string]any{"chunks": []any{map[string]any{"seq": 1, "stream": "stdout", "content": "hello"}}})
	if r.StatusCode != http.StatusNoContent {
		t.Fatalf("logs should 204, got %d", r.StatusCode)
	}

	r = reqAuth(t, srv, agentToken, http.MethodPost, "/v1/agent/"+execID+"/artifacts", map[string]any{"name": "out.txt", "content_type": "text/plain", "size_bytes": 3})
	if r.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("artifacts without storage should 503, got %d", r.StatusCode)
	}

	r = reqAuth(t, srv, agentToken, http.MethodPost, "/v1/agent/"+execID+"/complete", map[string]any{"exit_code": 0})
	if r.StatusCode != http.StatusOK {
		t.Fatalf("complete should 200, got %d", r.StatusCode)
	}

	runID := mustMapString(t, mustMap(t, created, "run"), "id")
	finalizeRunViaWorker(t, q, runID)
}

func reqJSON(t *testing.T, srv *httptest.Server, apiKey, method, path string, body any) *http.Response {
	t.Helper()
	var b []byte
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, srv.URL+path, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func reqAuth(t *testing.T, srv *httptest.Server, tok, method, path string, body any) *http.Response {
	t.Helper()
	var b []byte
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, srv.URL+path, bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func rawReq(t *testing.T, srv *httptest.Server, method, path, token string, body []byte) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decode(t *testing.T, r *http.Response, out any) {
	t.Helper()
	defer r.Body.Close()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatalf("decode failed: %v body=%s", err, string(b))
	}
}

func mustMap(t *testing.T, m map[string]any, k string) map[string]any {
	t.Helper()
	v, ok := m[k].(map[string]any)
	if !ok {
		t.Fatalf("missing map key %s", k)
	}
	return v
}

func mustSlice(t *testing.T, m map[string]any, k string) []any {
	t.Helper()
	v, ok := m[k].([]any)
	if !ok {
		t.Fatalf("missing slice key %s", k)
	}
	return v
}

func mustMapAny(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatal("not a map")
	}
	return m
}

func mustMapString(t *testing.T, m map[string]any, k string) string {
	t.Helper()
	v, ok := m[k].(string)
	if !ok || v == "" {
		t.Fatalf("missing string key %s", k)
	}
	return v
}

func mustString(t *testing.T, m map[string]any, k string) string {
	t.Helper()
	v, ok := m[k].(string)
	if !ok || v == "" {
		t.Fatalf("missing string key %s", k)
	}
	return v
}
