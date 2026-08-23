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
func TestCSVWithCharsetAndBOMIsAccepted(t *testing.T) {
    h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
    body := bytes.NewBufferString("\ufeffN1,blue tit,2026-01-02T03:04:05Z,0.7,7\n")
    req := httptest.NewRequest(http.MethodPost, "/v1/observations", body)
    req.Header.Set("Content-Type", "text/csv; charset=utf-8")
    rec := httptest.NewRecorder(); h.Routes().ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated { t.Fatalf("CSV with charset/BOM rejected: code=%d body=%s", rec.Code, rec.Body.String()) }
    if !bytes.Contains(rec.Body.Bytes(), []byte(`"site":"N1"`)) { t.Fatalf("BOM was not removed: %s", rec.Body.String()) }
}
