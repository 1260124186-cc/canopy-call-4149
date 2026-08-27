package policy

import "math"

func ConfidenceDistance(a, b float64) float64    { return math.Abs(a - b) }
func ConfidenceWithin(v, low, high float64) bool { return v >= low && v <= high }
func ConfidencePercent(v float64) int {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 100
	}
	return int(math.Round(v * 100))
}
func ConfidenceBandName(v float64) string           { return QualityLabel(BandForConfidence(v)) }
func ConfidenceImproved(before, after float64) bool { return after > before }
func ConfidenceAverage(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total / float64(len(values))
}
