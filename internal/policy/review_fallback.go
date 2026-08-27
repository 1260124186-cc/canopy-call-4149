package policy

import "example.com/canopy-call/internal/domain"

// FallbackReviewStatus returns the review status unchanged so that callers
// can detect and reject values not represented by the review policy instead
// of silently coercing them to rejected.
func FallbackReviewStatus(status domain.ReviewStatus) domain.ReviewStatus {
	return status
}
