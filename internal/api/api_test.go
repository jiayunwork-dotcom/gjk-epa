package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func clearanceBody() []byte {
	b, err := os.ReadFile("../../example/clearance-rect.json")
	if err != nil {
		return []byte(`{"name":"clearance-rect","body_a":{"vertices":[[-1,-1],[1,-1],[1,1],[-1,1]]},"body_b":{"vertices":[[3,-1],[5,-1],[5,1],[3,1]]}}`)
	}
	return b
}

func TestHealth(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("health body %q", rec.Body.String())
	}
}

func TestQuerySeparated(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(clearanceBody()))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("query code %d body %s", rec.Code, rec.Body.String())
	}
	var resp queryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Contact != "separated" {
		t.Fatalf("contact %q", resp.Contact)
	}
	if resp.Distance < 1.9 || resp.Distance > 2.1 {
		t.Fatalf("distance %v want ~2", resp.Distance)
	}
}

func TestQueryConcaveRejected(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"name":"notch","body_a":{"vertices":[[0,0],[3,0],[3,3],[1,1],[0,3]]},"body_b":{"vertices":[[10,0],[12,0],[12,2],[10,2]]}}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestRulesEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/rules", bytes.NewReader(clearanceBody()))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rules code %d body %s", rec.Code, rec.Body.String())
	}
}

func TestQueryMethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/query", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}
