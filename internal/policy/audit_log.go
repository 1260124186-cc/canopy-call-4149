package policy

import (
	"example.com/canopy-call/internal/domain"
	"fmt"
	"sort"
	"time"
)

type AuditLog struct{ events []AuditEvent }

func NewAuditLog() *AuditLog { return &AuditLog{events: make([]AuditEvent, 0)} }
func (l *AuditLog) Append(event AuditEvent) error {
	if !event.Valid() {
		return fmt.Errorf("invalid audit event")
	}
	l.events = append(l.events, event)
	return nil
}
func (l *AuditLog) All() []AuditEvent {
	out := append([]AuditEvent(nil), l.events...)
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.Before(out[j].OccurredAt) })
	return out
}
func (l *AuditLog) ForObservation(id string) []AuditEvent {
	out := make([]AuditEvent, 0)
	for _, event := range l.events {
		if event.ObservationID == id {
			out = append(out, event)
		}
	}
	return out
}
func (l *AuditLog) Latest(id string) (AuditEvent, bool) {
	rows := l.ForObservation(id)
	if len(rows) == 0 {
		return AuditEvent{}, false
	}
	return rows[len(rows)-1], true
}
func (l *AuditLog) Count() int { return len(l.events) }
func (l *AuditLog) CountReviews() int {
	n := 0
	for _, event := range l.events {
		if event.IsReview() {
			n++
		}
	}
	return n
}
func (l *AuditLog) Since(at time.Time) []AuditEvent {
	out := make([]AuditEvent, 0)
	for _, event := range l.events {
		if !event.OccurredAt.Before(at) {
			out = append(out, event)
		}
	}
	return out
}
func (l *AuditLog) Statuses(id string) []domain.ReviewStatus {
	rows := l.ForObservation(id)
	out := make([]domain.ReviewStatus, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Status)
	}
	return out
}
