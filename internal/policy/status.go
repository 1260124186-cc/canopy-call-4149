package policy

import (
	"example.com/canopy-call/internal/domain"
	"strings"
)

func CanTransition(from, to domain.ReviewStatus) bool {
	if from == domain.StatusPending {
		return to == domain.StatusApproved || to == domain.StatusRejected
	}
	return false
}
func IsReviewed(status domain.ReviewStatus) bool {
	return status == domain.StatusApproved || status == domain.StatusRejected
}
func StatusRank(status domain.ReviewStatus) int {
	switch status {
	case domain.StatusPending:
		return 1
	case domain.StatusApproved:
		return 2
	case domain.StatusRejected:
		return 3
	default:
		return 0
	}
}
func StatusName(status domain.ReviewStatus) string {
	if status == "" {
		return "unknown"
	}
	return string(status)
}
func StatusList() []domain.ReviewStatus {
	return []domain.ReviewStatus{domain.StatusPending, domain.StatusApproved, domain.StatusRejected}
}

func CanonicalStatus(status domain.ReviewStatus) domain.ReviewStatus {
	return domain.ReviewStatus(strings.ToLower(strings.TrimSpace(string(status))))
}
