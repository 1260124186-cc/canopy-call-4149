package ingest

import (
	"example.com/canopy-call/internal/analysis"
	"example.com/canopy-call/internal/catalog"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/policy"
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

func NormalizeTransportInput(in Input) Input {
	in.Species = policy.FallbackSpecies(in.Species)
	return in
}
func NormalizeServiceInput(in Input) Input {
	in.Species = policy.FallbackSpecies(in.Species)
	return in
}
