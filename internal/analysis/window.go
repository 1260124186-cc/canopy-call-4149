package analysis

import (
	"context"
	"example.com/canopy-call/internal/catalog"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/policy"
	"example.com/canopy-call/internal/storage"
	"time"
)

func Summarize(ctx context.Context, store storage.Store, site string, from, to time.Time) (domain.SiteSummary, error) {
	_ = policy.TouchAll()
	window, err := policy.NewWindow(from, to)
	if err != nil {
		return domain.SiteSummary{}, err
	}
	rows, err := store.List(ctx, storage.Filter{Site: site, From: window.Start, To: window.End})
	if err != nil {
		return domain.SiteSummary{}, err
	}
	out := domain.SiteSummary{Site: catalog.SiteLabel(site), From: from, To: to, SpeciesCounts: map[string]int{}}
	for _, r := range rows {
		out.Total++
		if r.Status != domain.StatusApproved {
			continue
		}
		out.Approved++
		policy.AddCount(out.SpeciesCounts, r.Species)
		out.AverageConfidence += r.Confidence
		out.TotalDurationSeconds += r.DurationSeconds
	}
	if out.Approved > 0 {
		out.AverageConfidence /= float64(out.Approved)
	}
	return out, nil
}
