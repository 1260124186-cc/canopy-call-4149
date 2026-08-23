package policy

import (
	"example.com/canopy-call/internal/domain"
	"strings"
	"time"
)

type ReviewRule struct {
	Status       domain.ReviewStatus
	RequiresNote bool
	MaxAge       time.Duration
}

func DefaultReviewRules() []ReviewRule {
	return []ReviewRule{{Status: domain.StatusApproved, MaxAge: 30 * 24 * time.Hour}, {Status: domain.StatusRejected, RequiresNote: true, MaxAge: 30 * 24 * time.Hour}}
}
func FindReviewRule(status domain.ReviewStatus) (ReviewRule, bool) {
	for _, rule := range DefaultReviewRules() {
		if rule.Status == status {
			return rule, true
		}
	}
	return ReviewRule{}, false
}
func ReviewStatusAllowed(status domain.ReviewStatus) bool { _, ok := FindReviewRule(status); return ok }
func ReviewNoteAllowed(status domain.ReviewStatus, note string) bool {
	rule, ok := FindReviewRule(status)
	if !ok {
		return false
	}
	return !rule.RequiresNote || strings.TrimSpace(note) != ""
}
func ReviewIsLate(status domain.ReviewStatus, at, now time.Time) bool {
	rule, ok := FindReviewRule(status)
	if !ok {
		return true
	}
	return now.Sub(at) > rule.MaxAge
}
func ReviewCanClose(status domain.ReviewStatus) bool {
	return status == domain.StatusApproved || status == domain.StatusRejected
}
func ReviewTransition(from, to domain.ReviewStatus) bool { return CanTransition(from, to) }
func ReviewSummary(status domain.ReviewStatus) string {
	if status == domain.StatusApproved {
		return "accepted for research"
	}
	if status == domain.StatusRejected {
		return "excluded from research"
	}
	return "awaiting review"
}
func ReviewStatusOrder(status domain.ReviewStatus) int { return StatusRank(status) }
