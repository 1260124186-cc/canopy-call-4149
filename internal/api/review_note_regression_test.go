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

func TestRejectReviewRequiresNote(t *testing.T) {
	h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
	create := httptest.NewRecorder()
	h.Routes().ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"site":"N1","species":"great tit","observed_at":"2026-01-02T03:04:05Z","confidence":0.8,"duration_seconds":10}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create code=%d body=%s", create.Code, create.Body.String())
	}
	var row map[string]any
	if err := json.Unmarshal(create.Body.Bytes(), &row); err != nil {
		t.Fatal(err)
	}
	review := httptest.NewRecorder()
	h.Routes().ServeHTTP(review, httptest.NewRequest(http.MethodPost, "/v1/observations/"+row["id"].(string), bytes.NewBufferString(`{"status":"rejected","note":"   "}`)))
	if review.Code != http.StatusBadRequest {
		t.Fatalf("reject without note code=%d body=%s", review.Code, review.Body.String())
	}
}
