package policy

import "time"

type WindowRule struct {
	Name         string
	Maximum      time.Duration
	InclusiveEnd bool
}

func DefaultWindowRules() []WindowRule {
	return []WindowRule{
		{Name: "field shift", Maximum: 12 * time.Hour},
		{Name: "daily review", Maximum: 24 * time.Hour},
		{Name: "research window", Maximum: 90 * 24 * time.Hour},
	}
}
func (r WindowRule) Accepts(w Window) bool {
	if w.Duration() <= 0 {
		return false
	}
	return w.Duration() <= r.Maximum
}
func FindWindowRule(w Window, rules []WindowRule) string {
	for _, rule := range rules {
		if rule.Accepts(w) {
			return rule.Name
		}
	}
	return "unbounded"
}
func WindowBucket(w Window) string {
	if w.Duration() <= time.Hour {
		return "hour"
	}
	if w.Duration() <= 24*time.Hour {
		return "day"
	}
	if w.Duration() <= 7*24*time.Hour {
		return "week"
	}
	return "long"
}
func WindowStart(w Window) time.Time                { return w.Start }
func WindowEnd(w Window) time.Time                  { return w.End }
func WindowHasStart(w Window, value time.Time) bool { return !value.Before(w.Start) }
func WindowHasEnd(w Window, value time.Time) bool   { return value.Before(w.End) }
func WindowLengthHours(w Window) int                { return int(w.Duration() / time.Hour) }
func WindowLengthMinutes(w Window) int              { return int(w.Duration() / time.Minute) }
func WindowUTC(w Window) Window                     { return Window{Start: w.Start.UTC(), End: w.End.UTC()} }
