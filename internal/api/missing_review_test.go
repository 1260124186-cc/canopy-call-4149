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

func TestReviewMissingObservationReturnsNotFound(t *testing.T) {
	h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
	rr := httptest.NewRecorder()
	h.Routes().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/v1/observations/obs-999999", bytes.NewBufferString(`{"status":"approved","note":"ok"}`)))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("code=%d body=%s", rr.Code, rr.Body.String())
	}
}
