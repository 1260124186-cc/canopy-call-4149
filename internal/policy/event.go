package policy

import (
	"example.com/canopy-call/internal/domain"
	"strings"
	"time"
)

type AuditEvent struct {
	Kind          string
	ObservationID string
	Status        domain.ReviewStatus
	OccurredAt    time.Time
	Attributes    map[string]string
}

func NewAuditEvent(kind, id string, status domain.ReviewStatus, at time.Time) AuditEvent {
	return AuditEvent{Kind: kind, ObservationID: id, Status: status, OccurredAt: at.UTC(), Attributes: map[string]string{}}
}
func (e *AuditEvent) Put(key, value string) {
	if e.Attributes == nil {
		e.Attributes = map[string]string{}
	}
	e.Attributes[key] = strings.TrimSpace(value)
}
func (e AuditEvent) Has(key string) bool     { _, ok := e.Attributes[key]; return ok }
func (e AuditEvent) Value(key string) string { return e.Attributes[key] }
func (e AuditEvent) Valid() bool {
	return e.Kind != "" && e.ObservationID != "" && !e.OccurredAt.IsZero()
}
func (e AuditEvent) IsReview() bool { return e.Kind == "review" }
