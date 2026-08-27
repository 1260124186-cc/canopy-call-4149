package ingest

import (
	"example.com/canopy-call/internal/analysis"
	"example.com/canopy-call/internal/catalog"
	"example.com/canopy-call/internal/domain"
	"strings"
	"time"
)

type Input struct {
	Site            string    `json:"site"`
	Species         string    `json:"species"`
	ObservedAt      time.Time `json:"observed_at"`
	Confidence      float64   `json:"confidence"`
	DurationSeconds int       `json:"duration_seconds"`
}

func (in Input) ToObservation() domain.Observation {
	return domain.Observation{Site: catalog.NormalizeSite(in.Site), Species: catalog.NormalizeSpecies(in.Species), ObservedAt: in.ObservedAt.UTC(), Confidence: analysis.ClampConfidence(in.Confidence), DurationSeconds: in.DurationSeconds, Status: domain.StatusPending}
}
func CleanNote(note string) string { return strings.TrimSpace(strings.Join(strings.Fields(note), " ")) }

// NormalizeHTTPInput prepares untrusted transport input before application handling.
// Duration is intentionally left untouched so values exceeding the sampling
// limit surface as client errors during validation instead of being silently
// truncated below the threshold.
func NormalizeHTTPInput(in Input) Input {
	return in
}

// NormalizeWorkflowInput mirrors NormalizeHTTPInput for non-HTTP callers and
// likewise preserves the submitted duration for validation to reject.
func NormalizeWorkflowInput(in Input) Input {
	return in
}
