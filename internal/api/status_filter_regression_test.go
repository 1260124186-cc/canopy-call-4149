package api

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "example.com/canopy-call/internal/storage"
    "example.com/canopy-call/internal/telemetry"
    "example.com/canopy-call/internal/workflow"
)

func TestListRejectsUnknownStatus(t *testing.T) {
    h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
    rr := httptest.NewRecorder()
    h.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/v1/observations?site=N1&status=apprvoed", nil))
    if rr.Code != http.StatusBadRequest { t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String()) }
}
