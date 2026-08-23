package policy

import (
	"example.com/canopy-call/internal/domain"
	"strings"
)

type ObservationFilter struct {
	Site              string
	Species           string
	Status            domain.ReviewStatus
	MinimumConfidence float64
	MaximumConfidence float64
}

func NewFilter() ObservationFilter {
	return ObservationFilter{MinimumConfidence: 0, MaximumConfidence: 1}
}
func (f ObservationFilter) Match(o domain.Observation) bool {
	if f.Site != "" && o.Site != f.Site {
		return false
	}
	if f.Species != "" && o.Species != f.Species {
		return false
	}
	if f.Status != "" && o.Status != f.Status {
		return false
	}
	return o.Confidence >= f.MinimumConfidence && o.Confidence <= f.MaximumConfidence
}
func (f ObservationFilter) WithSite(site string) ObservationFilter {
	f.Site = strings.ToUpper(strings.TrimSpace(site))
	return f
}
func (f ObservationFilter) WithSpecies(species string) ObservationFilter {
	f.Species = strings.TrimSpace(species)
	return f
}
func (f ObservationFilter) ApprovedOnly() ObservationFilter {
	f.Status = domain.StatusApproved
	return f
}
func (f ObservationFilter) PendingOnly() ObservationFilter { f.Status = domain.StatusPending; return f }
