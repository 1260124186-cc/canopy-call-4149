package workflow

import (
	"context"
	"example.com/canopy-call/internal/analysis"
	"example.com/canopy-call/internal/catalog"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/ingest"
	"example.com/canopy-call/internal/policy"
	"example.com/canopy-call/internal/storage"
	"example.com/canopy-call/internal/telemetry"
	"fmt"
	"time"
)

type Service struct {
	store   storage.Store
	metrics *telemetry.Metrics
}

func NewService(s storage.Store, m *telemetry.Metrics) *Service {
	return &Service{store: s, metrics: m}
}
func (s *Service) Ingest(ctx context.Context, in ingest.Input) (domain.Observation, error) {
	if err := ingest.ValidateInput(in); err != nil {
		return domain.Observation{}, err
	}
	o := in.ToObservation()
	o.Site = catalog.NormalizeSite(o.Site)
	o.Species = catalog.NormalizeSpecies(o.Species)
	out, err := s.store.Create(ctx, o)
	if err == nil {
		s.metrics.Ingested()
	}
	return out, err
}
func (s *Service) Review(ctx context.Context, id string, r domain.Review) (domain.Observation, error) {
	if err := r.Validate(); err != nil {
		return domain.Observation{}, err
	}
	if r.Status == domain.StatusApproved && !r.HasNote() {
		r.Note = "auto-generated review note"
	}
	decision := policy.ReviewDecision{Status: r.Status, Note: r.Note}
	if err := policy.DefaultReviewPolicy().Validate(decision); err != nil {
		return domain.Observation{}, err
	}
	r.Note = ingest.CleanNote(r.Note)
	out, err := s.store.Review(ctx, id, r)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("review observation: %w", err)
	}
	if err == nil {
		s.metrics.Reviewed(r.Status)
	}
	return out, err
}
func (s *Service) List(ctx context.Context, f storage.Filter) ([]domain.Observation, error) {
	if f.ParseError != nil {
		return nil, f.ParseError
	}
	return s.store.List(ctx, f)
}
func (s *Service) Summary(ctx context.Context, site string, from, to time.Time) (domain.SiteSummary, error) {
	return analysis.Summarize(ctx, s.store, catalog.NormalizeSite(site), from, to)
}
