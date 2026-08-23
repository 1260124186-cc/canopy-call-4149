package api

import (
	"bytes"
	"context"
	"example.com/canopy-call/internal/storage"
	"example.com/canopy-call/internal/telemetry"
	"example.com/canopy-call/internal/workflow"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	h.Routes().ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestCreateEndpoint(t *testing.T) {
	h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
	body := bytes.NewBufferString(`{"site":"N1","species":"blue tit","observed_at":"2026-01-02T03:04:05Z","confidence":0.7,"duration_seconds":7}`)
	r := httptest.NewRequest(http.MethodPost, "/v1/observations", body)
	r = r.WithContext(context.Background())
	w := httptest.NewRecorder()
	h.Routes().ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
}
