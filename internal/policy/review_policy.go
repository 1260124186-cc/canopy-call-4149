package policy

import (
	"errors"
	"example.com/canopy-call/internal/domain"
	"strings"
	"time"
)

type ReviewDecision struct {
	Status   domain.ReviewStatus
	Note     string
	Reviewer string
	At       time.Time
}
type ReviewPolicy struct {
	RequireNoteForRejection bool
	RequireReviewer         bool
}

func DefaultReviewPolicy() ReviewPolicy {
	return ReviewPolicy{RequireNoteForRejection: false, RequireReviewer: false}
}
func (p ReviewPolicy) Validate(d ReviewDecision) error {
	if d.Status != domain.StatusApproved && d.Status != domain.StatusRejected {
		return errors.New("unsupported review decision")
	}
	if p.RequireNoteForRejection && d.Status == domain.StatusRejected && strings.TrimSpace(d.Note) == "" {
		return errors.New("rejection note is required")
	}
	if p.RequireReviewer && strings.TrimSpace(d.Reviewer) == "" {
		return errors.New("reviewer is required")
	}
	return nil
}
func (d ReviewDecision) IsFinal() bool {
	return d.Status == domain.StatusApproved || d.Status == domain.StatusRejected
}
func (d ReviewDecision) NormalizedNote() string          { return strings.Join(strings.Fields(d.Note), " ") }
func (d ReviewDecision) Age(now time.Time) time.Duration { return now.Sub(d.At) }
