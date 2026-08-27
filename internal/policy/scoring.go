package policy

import "math"

type ScoreVector struct {
	Detection   float64
	Coverage    float64
	Consistency float64
	Timeliness  float64
}

func NewScoreVector() ScoreVector {
	return ScoreVector{}
}

func (s ScoreVector) Valid() bool {
	return validScore(s.Detection) && validScore(s.Coverage) && validScore(s.Consistency) && validScore(s.Timeliness)
}

func validScore(value float64) bool {
	return value >= 0 && value <= 1 && !math.IsNaN(value)
}

func (s ScoreVector) Total() float64 {
	return s.Detection + s.Coverage + s.Consistency + s.Timeliness
}

func (s ScoreVector) Average() float64 {
	return s.Total() / 4
}

func (s ScoreVector) Weighted(weights ScoreVector) float64 {
	return s.Detection*weights.Detection + s.Coverage*weights.Coverage + s.Consistency*weights.Consistency + s.Timeliness*weights.Timeliness
}

func DefaultScoreWeights() ScoreVector {
	return ScoreVector{Detection: .35, Coverage: .25, Consistency: .25, Timeliness: .15}
}

func ScoreForConfidence(confidence float64) float64 {
	if !validScore(confidence) {
		return 0
	}
	return math.Min(1, math.Max(0, confidence))
}

func ScoreForDuration(seconds int) float64 {
	if seconds <= 0 {
		return 0
	}
	if seconds >= 60 {
		return 1
	}
	return float64(seconds) / 60
}

func ScoreForRevision(revision int) float64 {
	if revision <= 0 {
		return 0
	}
	if revision >= 5 {
		return 1
	}
	return float64(revision) / 5
}

func ScoreDelta(before, after ScoreVector) ScoreVector {
	return ScoreVector{Detection: after.Detection - before.Detection, Coverage: after.Coverage - before.Coverage, Consistency: after.Consistency - before.Consistency, Timeliness: after.Timeliness - before.Timeliness}
}

func ScoreImproved(before, after ScoreVector) bool {
	return after.Total() > before.Total()
}

func ScoreBand(value float64) string {
	if value < .25 {
		return "weak"
	}
	if value < .5 {
		return "developing"
	}
	if value < .75 {
		return "good"
	}
	return "excellent"
}

func ScoreLabel(vector ScoreVector) string {
	return ScoreBand(vector.Average())
}

func ScorePercent(value float64) int {
	bounded := ScoreForConfidence(value)
	return int(math.Round(bounded*100 + 0.0001))
}

func ScoreVectorPercent(vector ScoreVector) map[string]int {
	return map[string]int{
		"detection":   ScorePercent(vector.Detection),
		"coverage":    ScorePercent(vector.Coverage),
		"consistency": ScorePercent(vector.Consistency),
		"timeliness":  ScorePercent(vector.Timeliness),
	}
}

func ScoreWithin(value, low, high float64) bool {
	return value >= low && value <= high
}

func ScoreClamp(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	return math.Min(1, math.Max(0, value))
}

func ScoreMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += ScoreClamp(value)
	}
	return total / float64(len(values))
}

func ScoreVariance(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	mean := ScoreMean(values)
	total := 0.0
	for _, value := range values {
		difference := ScoreClamp(value) - mean
		total += difference * difference
	}
	return total / float64(len(values))
}

func ScoreStable(values []float64) bool {
	return ScoreVariance(values) <= .05
}

func ScoreSummary(vector ScoreVector) map[string]any {
	return map[string]any{"average": vector.Average(), "band": ScoreLabel(vector), "percent": ScorePercent(vector.Average()), "valid": vector.Valid()}
}

func ScoreFromParts(confidence float64, duration, revision int) ScoreVector {
	base := ScoreForConfidence(confidence)
	return ScoreVector{Detection: base, Coverage: ScoreForDuration(duration), Consistency: ScoreForRevision(revision), Timeliness: base}
}

func ScoreThresholdMet(vector ScoreVector, threshold float64) bool {
	return vector.Average() >= threshold
}

func ScoreGap(vector ScoreVector) float64 {
	return 1 - ScoreClamp(vector.Average())
}

func ScoreRisk(vector ScoreVector) string {
	gap := ScoreGap(vector)
	if gap >= .75 {
		return "high"
	}
	if gap >= .5 {
		return "medium"
	}
	return "low"
}
