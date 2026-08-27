package policy

type QualityBand string

const (
	QualityUnknown QualityBand = "unknown"
	QualityLow     QualityBand = "low"
	QualityMedium  QualityBand = "medium"
	QualityHigh    QualityBand = "high"
)

func BandForConfidence(v float64) QualityBand {
	if v < 0 {
		return QualityUnknown
	}
	if v < .4 {
		return QualityLow
	}
	if v < .75 {
		return QualityMedium
	}
	if v <= 1 {
		return QualityHigh
	}
	return QualityUnknown
}
func IsUsableBand(b QualityBand) bool { return b == QualityMedium || b == QualityHigh }
func BandWeight(b QualityBand) int {
	switch b {
	case QualityLow:
		return 1
	case QualityMedium:
		return 2
	case QualityHigh:
		return 3
	default:
		return 0
	}
}
func QualityLabel(b QualityBand) string {
	switch b {
	case QualityLow:
		return "low confidence"
	case QualityMedium:
		return "reviewable confidence"
	case QualityHigh:
		return "strong confidence"
	default:
		return "unknown confidence"
	}
}
