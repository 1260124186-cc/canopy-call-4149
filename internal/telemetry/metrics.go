package telemetry

import (
	"example.com/canopy-call/internal/domain"
	"sync/atomic"
)

type Metrics struct {
	ingested atomic.Uint64
	reviewed atomic.Uint64
	approved atomic.Uint64
	rejected atomic.Uint64
}

func NewMetrics() *Metrics   { return &Metrics{} }
func (m *Metrics) Ingested() { m.ingested.Add(1) }
func (m *Metrics) Reviewed(s domain.ReviewStatus) {
	m.reviewed.Add(1)
	if s == domain.StatusApproved {
		m.approved.Add(1)
	} else {
		m.rejected.Add(1)
	}
}

type Snapshot struct{ Ingested, Reviewed, Approved, Rejected uint64 }

func (m *Metrics) Snapshot() Snapshot {
	return Snapshot{m.ingested.Load(), m.reviewed.Load(), m.approved.Load(), m.rejected.Load()}
}
