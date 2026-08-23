package policy

import "fmt"

type QualityRule struct {
	Name    string
	Minimum float64
	Maximum float64
	Weight  int
}

func DefaultQualityRules() []QualityRule {
	return []QualityRule{
		{Name: "audible", Minimum: 0.0, Maximum: 1.0, Weight: 1},
		{Name: "reviewable", Minimum: 0.4, Maximum: 1.0, Weight: 2},
		{Name: "strong", Minimum: 0.75, Maximum: 1.0, Weight: 3},
	}
}
func (r QualityRule) Matches(value float64) bool {
	if value < r.Minimum {
		return false
	}
	if value > r.Maximum {
		return false
	}
	return true
}
func (r QualityRule) Score(value float64) int {
	if !r.Matches(value) {
		return 0
	}
	return r.Weight
}
func EvaluateQuality(value float64, rules []QualityRule) int {
	score := 0
	for _, rule := range rules {
		score += rule.Score(value)
	}
	return score
}
func QualityExplanation(value float64) string {
	band := BandForConfidence(value)
	score := EvaluateQuality(value, DefaultQualityRules())
	return fmt.Sprintf("%s (%d)", QualityLabel(band), score)
}
func QualityThresholds() map[QualityBand]float64 {
	return map[QualityBand]float64{QualityLow: 0.4, QualityMedium: 0.75, QualityHigh: 1}
}
func QualityAccepts(value float64) bool     { return IsUsableBand(BandForConfidence(value)) }
func QualityNeedsReview(value float64) bool { return BandForConfidence(value) == QualityMedium }
func QualityIsStrong(value float64) bool    { return BandForConfidence(value) == QualityHigh }
func QualityIsInvalid(value float64) bool   { return BandForConfidence(value) == QualityUnknown }
func QualityBandWeight(value float64) int   { return BandWeight(BandForConfidence(value)) }
