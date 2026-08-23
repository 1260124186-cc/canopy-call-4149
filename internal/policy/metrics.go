package policy

import (
	"example.com/canopy-call/internal/domain"
	"sort"
	"time"
)

type ObservationMetrics struct {
	BySite     map[string]int
	BySpecies  map[string]int
	ByStatus   map[domain.ReviewStatus]int
	Confidence []float64
	Durations  []int
	First      time.Time
	Last       time.Time
}

func NewObservationMetrics() *ObservationMetrics {
	return &ObservationMetrics{
		BySite:     map[string]int{},
		BySpecies:  map[string]int{},
		ByStatus:   map[domain.ReviewStatus]int{},
		Confidence: []float64{},
		Durations:  []int{},
	}
}

func (m *ObservationMetrics) Add(observation domain.Observation) {
	m.BySite[observation.Site]++
	m.BySpecies[observation.Species]++
	m.ByStatus[observation.Status]++
	m.Confidence = append(m.Confidence, observation.Confidence)
	m.Durations = append(m.Durations, observation.DurationSeconds)
	if m.First.IsZero() || observation.ObservedAt.Before(m.First) {
		m.First = observation.ObservedAt
	}
	if m.Last.IsZero() || observation.ObservedAt.After(m.Last) {
		m.Last = observation.ObservedAt
	}
}

func (m *ObservationMetrics) AddAll(rows []domain.Observation) {
	for _, row := range rows {
		m.Add(row)
	}
}

func (m *ObservationMetrics) Count() int {
	return len(m.Confidence)
}

func (m *ObservationMetrics) SiteCount() int {
	return len(m.BySite)
}

func (m *ObservationMetrics) SpeciesCount() int {
	return len(m.BySpecies)
}

func (m *ObservationMetrics) StatusCount(status domain.ReviewStatus) int {
	return m.ByStatus[status]
}

func (m *ObservationMetrics) AverageConfidence() float64 {
	return ConfidenceAverage(m.Confidence)
}

func (m *ObservationMetrics) MedianConfidence() float64 {
	return Median(m.Confidence)
}

func (m *ObservationMetrics) MinimumConfidence() float64 {
	if len(m.Confidence) == 0 {
		return 0
	}
	aggregate := AggregateValues(m.Confidence)
	return aggregate.Minimum
}

func (m *ObservationMetrics) MaximumConfidence() float64 {
	if len(m.Confidence) == 0 {
		return 0
	}
	aggregate := AggregateValues(m.Confidence)
	return aggregate.Maximum
}

func (m *ObservationMetrics) TotalDuration() int {
	total := 0
	for _, seconds := range m.Durations {
		total += seconds
	}
	return total
}

func (m *ObservationMetrics) AverageDuration() float64 {
	if len(m.Durations) == 0 {
		return 0
	}
	return float64(m.TotalDuration()) / float64(len(m.Durations))
}

func (m *ObservationMetrics) Sites() []string {
	values := make([]string, 0, len(m.BySite))
	for site := range m.BySite {
		values = append(values, site)
	}
	sort.Strings(values)
	return values
}

func (m *ObservationMetrics) Species() []string {
	values := make([]string, 0, len(m.BySpecies))
	for species := range m.BySpecies {
		values = append(values, species)
	}
	sort.Strings(values)
	return values
}

func (m *ObservationMetrics) TopSpecies() string {
	return TopKey(m.BySpecies)
}

func (m *ObservationMetrics) TopSpeciesCount() int {
	name := m.TopSpecies()
	return m.BySpecies[name]
}

func (m *ObservationMetrics) HasStatus(status domain.ReviewStatus) bool {
	return m.ByStatus[status] > 0
}

func (m *ObservationMetrics) ApprovedRatio() float64 {
	if m.Count() == 0 {
		return 0
	}
	return float64(m.StatusCount(domain.StatusApproved)) / float64(m.Count())
}

func (m *ObservationMetrics) RejectedRatio() float64 {
	if m.Count() == 0 {
		return 0
	}
	return float64(m.StatusCount(domain.StatusRejected)) / float64(m.Count())
}

func (m *ObservationMetrics) PendingRatio() float64 {
	if m.Count() == 0 {
		return 0
	}
	return float64(m.StatusCount(domain.StatusPending)) / float64(m.Count())
}

func (m *ObservationMetrics) DurationRange() int {
	if len(m.Durations) == 0 {
		return 0
	}
	minimum := m.Durations[0]
	maximum := m.Durations[0]
	for _, value := range m.Durations[1:] {
		if value < minimum {
			minimum = value
		}
		if value > maximum {
			maximum = value
		}
	}
	return maximum - minimum
}

func (m *ObservationMetrics) QualityScore() int {
	score := 0
	for _, confidence := range m.Confidence {
		score += QualityBandWeight(confidence)
	}
	return score
}

func (m *ObservationMetrics) QualitySummary() map[QualityBand]int {
	out := map[QualityBand]int{}
	for _, confidence := range m.Confidence {
		out[BandForConfidence(confidence)]++
	}
	return out
}

func (m *ObservationMetrics) InWindow(window Window) int {
	count := 0
	for _, at := range []time.Time{m.First, m.Last} {
		if window.Contains(at) {
			count++
		}
	}
	return count
}

func (m *ObservationMetrics) Clone() *ObservationMetrics {
	out := NewObservationMetrics()
	for key, value := range m.BySite {
		out.BySite[key] = value
	}
	for key, value := range m.BySpecies {
		out.BySpecies[key] = value
	}
	for key, value := range m.ByStatus {
		out.ByStatus[key] = value
	}
	out.Confidence = append(out.Confidence, m.Confidence...)
	out.Durations = append(out.Durations, m.Durations...)
	out.First = m.First
	out.Last = m.Last
	return out
}

func (m *ObservationMetrics) Reset() {
	m.BySite = map[string]int{}
	m.BySpecies = map[string]int{}
	m.ByStatus = map[domain.ReviewStatus]int{}
	m.Confidence = []float64{}
	m.Durations = []int{}
	m.First = time.Time{}
	m.Last = time.Time{}
}
