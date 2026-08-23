package api

import (
    "bytes"
    "example.com/canopy-call/internal/storage"
    "example.com/canopy-call/internal/telemetry"
    "example.com/canopy-call/internal/workflow"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestCreateRejectsDurationOverCollectionLimit(t *testing.T) {
    h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
    body := bytes.NewBufferString(`{"site":"N1","species":"blue tit","observed_at":"2026-01-02T03:04:05Z","confidence":0.8,"duration_seconds":3900}`)
    rec := httptest.NewRecorder()
    h.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/observations", body))
    if rec.Code != http.StatusBadRequest {
        t.Fatalf("over-limit duration accepted: code=%d body=%s", rec.Code, rec.Body.String())
    }
    list := httptest.NewRecorder()
    h.Routes().ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/v1/observations", nil))
    if list.Code != http.StatusOK || list.Body.String() != "[]\n" {
        t.Fatalf("rejected observation changed list: code=%d body=%s", list.Code, list.Body.String())
    }
}
