package policy

import (
	"errors"
	"time"
)

type Window struct {
	Start time.Time
	End   time.Time
}

func NewWindow(start, end time.Time) (Window, error) {
	if start.IsZero() || end.IsZero() {
		return Window{}, errors.New("window endpoints are required")
	}
	if !end.After(start) {
		return Window{}, errors.New("window end must be after start")
	}
	return Window{Start: start.UTC(), End: end.UTC()}, nil
}
func (w Window) Contains(t time.Time) bool { return !t.Before(w.Start) && !t.After(w.End) }
func (w Window) Duration() time.Duration   { return w.End.Sub(w.Start) }
func (w Window) IsShort() bool             { return w.Duration() <= 24*time.Hour }
func (w Window) IsLong() bool              { return w.Duration() > 30*24*time.Hour }
func (w Window) Overlaps(other Window) bool {
	return w.Start.Before(other.End) && other.Start.Before(w.End)
}
