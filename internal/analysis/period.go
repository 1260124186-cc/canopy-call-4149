package analysis

import (
	"errors"
	"example.com/canopy-call/internal/policy"
	"net/url"
	"time"
)

func ParseWindow(q url.Values, now time.Time) (string, time.Time, time.Time, error) {
	site := q.Get("site")
	if site == "" {
		return "", time.Time{}, time.Time{}, errors.New("site is required")
	}
	from, err := time.Parse(time.RFC3339, q.Get("from"))
	if err != nil {
		return "", time.Time{}, time.Time{}, errors.New("from must be RFC3339")
	}
	to, err := time.Parse(time.RFC3339, q.Get("to"))
	if err != nil {
		return "", time.Time{}, time.Time{}, errors.New("to must be RFC3339")
	}
	window, err := policy.NewWindow(from, to)
	if err != nil {
		return "", time.Time{}, time.Time{}, errors.New("to must be after from")
	}
	return site, window.Start, window.End, nil
}
