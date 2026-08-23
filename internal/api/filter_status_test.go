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
func TestListRejectsUnknownStatusInsteadOfDroppingFilter(t *testing.T) {
 h:=NewHandler(workflow.NewService(storage.NewMemoryStore(),telemetry.NewMetrics()),telemetry.NewMetrics())
 created:=httptest.NewRecorder(); h.Routes().ServeHTTP(created,httptest.NewRequest(http.MethodPost,"/v1/observations",bytes.NewBufferString(`{"site":"N1","species":"blue tit","observed_at":"2026-01-02T03:04:05Z","confidence":0.8,"duration_seconds":10}`)))
 if created.Code != http.StatusCreated { t.Fatalf("create %d",created.Code) }
 rec:=httptest.NewRecorder();h.Routes().ServeHTTP(rec,httptest.NewRequest(http.MethodGet,"/v1/observations?status=archived",nil))
 if rec.Code != http.StatusBadRequest {t.Fatalf("unknown status leaked unfiltered records: code=%d body=%s",rec.Code,rec.Body.String())}
}
