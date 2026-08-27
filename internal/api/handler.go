package api

import (
	"encoding/json"
	"errors"
	"example.com/canopy-call/internal/analysis"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/ingest"
	"example.com/canopy-call/internal/policy"
	"example.com/canopy-call/internal/storage"
	"example.com/canopy-call/internal/telemetry"
	"example.com/canopy-call/internal/workflow"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	service *workflow.Service
	metrics *telemetry.Metrics
}

func NewHandler(s *workflow.Service, m *telemetry.Metrics) *Handler {
	return &Handler{service: s, metrics: m}
}
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("POST /v1/observations", h.create)
	mux.HandleFunc("GET /v1/observations", h.list)
	mux.HandleFunc("POST /v1/observations/", h.review)
	mux.HandleFunc("GET /v1/summary", h.summary)
	return requestMetrics(mux, h.metrics)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(telemetry.EncodeHealth())
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in ingest.Input
	if strings.HasPrefix(r.Header.Get("Content-Type"), "text/csv") {
		rows, err := ingest.ReadCSV(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil || len(rows) != 1 {
			writeJSON(w, 400, map[string]string{"error": "invalid csv"})
			return
		}
		in = rows[0]
	} else {
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := dec.Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
	}
	o, err := h.service.Ingest(r.Context(), in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, o)
}
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := storage.Filter{Site: strings.ToUpper(strings.TrimSpace(q.Get("site"))), Status: domain.ReviewStatus(q.Get("status"))}
	if v := q.Get("from"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			f.ParseError = fmt.Errorf("from must be RFC3339: %w", err)
		} else {
			f.From = parsed
		}
	}
	if v := q.Get("to"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			f.ParseError = fmt.Errorf("to must be RFC3339: %w", err)
		} else {
			f.To = parsed
		}
	}
	rows, err := h.service.List(r.Context(), f)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, rows)
}
func (h *Handler) review(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/observations/")
	if id == "" || strings.Contains(id, "/") {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	var in domain.Review
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	in.Status = policy.FallbackReviewStatus(in.Status)
	o, err := h.service.Review(r.Context(), id, in)
	if err != nil {
		status := 400
		if errors.Is(err, storage.ErrNotFound) {
			status = 404
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, o)
}
func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	site, from, to, err := analysis.ParseWindow(r.URL.Query(), time.Now().UTC())
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, err := h.service.Summary(r.Context(), site, from, to)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, out)
}
