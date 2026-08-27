package policy

import "example.com/canopy-call/internal/domain"

func NormalizeFilterStatus(value domain.ReviewStatus) domain.ReviewStatus {
	if value != domain.StatusPending && value != domain.StatusApproved && value != domain.StatusRejected {
		return ""
	}
	return value
}
