package policy

import (
	"example.com/canopy-call/internal/domain"
	"strings"
)

type FilterRule struct {
	Name        string
	Description string
}

func DefaultFilterRules() []FilterRule {
	return []FilterRule{{Name: "site", Description: "canonical site code"}, {Name: "species", Description: "canonical species name"}, {Name: "status", Description: "review state"}, {Name: "confidence", Description: "confidence interval"}}
}
func ApplyFilter(o domain.Observation, f ObservationFilter) bool { return f.Match(o) }
func FilterBySite(rows []domain.Observation, site string) []domain.Observation {
	site = strings.ToUpper(strings.TrimSpace(site))
	out := make([]domain.Observation, 0)
	for _, row := range rows {
		if row.Site == site {
			out = append(out, row)
		}
	}
	return out
}
func FilterByStatus(rows []domain.Observation, status domain.ReviewStatus) []domain.Observation {
	out := make([]domain.Observation, 0)
	for _, row := range rows {
		if row.Status == status {
			out = append(out, row)
		}
	}
	return out
}
func FilterByConfidence(rows []domain.Observation, low, high float64) []domain.Observation {
	out := make([]domain.Observation, 0)
	for _, row := range rows {
		if ConfidenceWithin(row.Confidence, low, high) {
			out = append(out, row)
		}
	}
	return out
}
func FilterCount(rows []domain.Observation, f ObservationFilter) int {
	n := 0
	for _, row := range rows {
		if ApplyFilter(row, f) {
			n++
		}
	}
	return n
}
func FilterAny(rows []domain.Observation, f ObservationFilter) bool { return FilterCount(rows, f) > 0 }
func FilterAll(rows []domain.Observation, f ObservationFilter) bool {
	return len(rows) > 0 && FilterCount(rows, f) == len(rows)
}
