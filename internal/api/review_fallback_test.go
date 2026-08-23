package api

import (
    "bytes"
    "encoding/json"
    "example.com/canopy-call/internal/storage"
    "example.com/canopy-call/internal/telemetry"
    "example.com/canopy-call/internal/workflow"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestReviewRejectsUnknownStatusWithoutClosingObservation(t *testing.T) {
    h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
    created := httptest.NewRecorder()
    h.Routes().ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"site":"N1","species":"blue tit","observed_at":"2026-01-02T03:04:05Z","confidence":0.8,"duration_seconds":10}`)))
    if created.Code != http.StatusCreated { t.Fatalf("create: %d %s", created.Code, created.Body.String()) }
    var row struct{ ID string `json:"id"` }
    if err := json.Unmarshal(created.Body.Bytes(), &row); err != nil { t.Fatal(err) }
    review := httptest.NewRecorder()
    h.Routes().ServeHTTP(review, httptest.NewRequest(http.MethodPost, "/v1/observations/"+row.ID, bytes.NewBufferString(`{"status":"deferred","note":"later"}`)))
    if review.Code != http.StatusBadRequest { t.Fatalf("unknown status accepted: code=%d body=%s", review.Code, review.Body.String()) }
    list := httptest.NewRecorder()
    h.Routes().ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/v1/observations", nil))
    if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte(`"status":"pending"`)) { t.Fatalf("unknown review closed observation: %d %s", list.Code, list.Body.String()) }
}
