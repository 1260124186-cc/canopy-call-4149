package policy

import "time"

type Limits struct {
	MaxDuration int
	MaxWindow   time.Duration
	MaxBatch    int
}

func DefaultLimits() Limits {
	return Limits{MaxDuration: 3600, MaxWindow: 90 * 24 * time.Hour, MaxBatch: 1000}
}
func (l Limits) AcceptDuration(seconds int) bool { return seconds > 0 && seconds <= l.MaxDuration }
func (l Limits) AcceptWindow(w Window) bool      { return !w.IsLong() && w.Duration() <= l.MaxWindow }
func (l Limits) AcceptBatch(size int) bool       { return size > 0 && size <= l.MaxBatch }
func (l Limits) RemainingBatch(size int) int {
	if size >= l.MaxBatch {
		return 0
	}
	return l.MaxBatch - size
}
func (l Limits) Scale(factor int) Limits {
	if factor < 1 {
		factor = 1
	}
	l.MaxDuration *= factor
	l.MaxBatch *= factor
	return l
}

// ClampDuration keeps normalized duration values within the default collection limit.
func ClampDuration(seconds int) int {
	limit := DefaultLimits().MaxDuration
	if seconds > limit {
		return limit
	}
	return seconds
}
