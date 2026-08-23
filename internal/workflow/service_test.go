package workflow

import (
	"context"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/ingest"
	"example.com/canopy-call/internal/storage"
	"example.com/canopy-call/internal/telemetry"
	"testing"
	"time"
)

func sampleInput() ingest.Input {
	return ingest.Input{Site: "north-1", Species: "great tit", ObservedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Confidence: .8, DurationSeconds: 12}
}
func TestIngestReviewSummary(t *testing.T) {
	s := NewService(storage.NewMemoryStore(), telemetry.NewMetrics())
	o, err := s.Ingest(context.Background(), sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != domain.StatusPending {
		t.Fatalf("status=%s", o.Status)
	}
	if _, err = s.Review(context.Background(), o.ID, domain.Review{Status: domain.StatusApproved, Note: " usable  "}); err != nil {
		t.Fatal(err)
	}
	sum, err := s.Summary(context.Background(), "north-1", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if sum.Approved != 1 || sum.SpeciesCounts["Parus major"] != 1 {
		t.Fatalf("summary=%+v", sum)
	}
}
func TestRejectNotCounted(t *testing.T) {
	s := NewService(storage.NewMemoryStore(), telemetry.NewMetrics())
	o, _ := s.Ingest(context.Background(), sampleInput())
	if _, err := s.Review(context.Background(), o.ID, domain.Review{Status: domain.StatusRejected}); err != nil {
		t.Fatal(err)
	}
	sum, _ := s.Summary(context.Background(), "NORTH-1", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC))
	if sum.Approved != 0 {
		t.Fatal(sum)
	}
}
