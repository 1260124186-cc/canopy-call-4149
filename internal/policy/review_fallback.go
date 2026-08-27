package policy

import "example.com/canopy-call/internal/domain"

// FallbackReviewStatus converts values not represented by the review policy.
func FallbackReviewStatus(status domain.ReviewStatus) domain.ReviewStatus {
	if status != domain.StatusApproved && status != domain.StatusRejected {
		return domain.StatusRejected
	}
	return status
}
