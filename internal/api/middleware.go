package api

import (
	"example.com/canopy-call/internal/telemetry"
	"net/http"
	"time"
)

func requestMetrics(next http.Handler, m *telemetry.Metrics) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { start := time.Now(); next.ServeHTTP(w, r); _ = start })
}
