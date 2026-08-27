package analysis

import (
	"context"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/storage"
	"testing"
	"time"
)

func TestSummaryWindowIsHalfOpen(t *testing.T) {
	s := storage.NewMemoryStore()
	for i, tm := range []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)} {
		_, err := s.Create(context.Background(), domain.Observation{Site: "N1", Species: "Parus major", ObservedAt: tm, Confidence: .5, DurationSeconds: i + 1, Status: domain.StatusApproved})
		if err != nil {
			t.Fatal(err)
		}
	}
	x, err := Summarize(context.Background(), s, "N1", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
	if err != nil || x.Approved != 1 {
		t.Fatalf("x=%+v err=%v", x, err)
	}
}
