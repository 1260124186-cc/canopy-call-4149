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

func TestObservationWindowExcludesEndBoundary(t *testing.T) {
	h := NewHandler(workflow.NewService(storage.NewMemoryStore(), telemetry.NewMetrics()), telemetry.NewMetrics())
	for _, at := range []string{"2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z"} {
		create := httptest.NewRecorder()
		h.Routes().ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"site":"N1","species":"great tit","observed_at":"`+at+`","confidence":0.8,"duration_seconds":10}`)))
		if create.Code != http.StatusCreated {
			t.Fatalf("create code=%d body=%s", create.Code, create.Body.String())
		}
		var row map[string]any
		if err := json.Unmarshal(create.Body.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		review := httptest.NewRecorder()
		h.Routes().ServeHTTP(review, httptest.NewRequest(http.MethodPost, "/v1/observations/"+row["id"].(string), bytes.NewBufferString(`{"status":"approved","note":"ok"}`)))
		if review.Code != http.StatusOK {
			t.Fatalf("review code=%d body=%s", review.Code, review.Body.String())
		}
	}
	list := httptest.NewRecorder()
	h.Routes().ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/v1/observations?site=N1&from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list code=%d body=%s", list.Code, list.Body.String())
	}
	var rows []map[string]any
	if err := json.Unmarshal(list.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows=%s", list.Body.String())
	}
	summary := httptest.NewRecorder()
	h.Routes().ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/v1/summary?site=N1&from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z", nil))
	if summary.Code != http.StatusOK {
		t.Fatalf("summary code=%d body=%s", summary.Code, summary.Body.String())
	}
	var result map[string]any
	if err := json.Unmarshal(summary.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["total"].(float64) != 1 {
		t.Fatalf("summary=%s", summary.Body.String())
	}
}
