package storage

import (
	"context"
	"errors"
	"example.com/canopy-call/internal/domain"
	"example.com/canopy-call/internal/policy"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("observation not found")

type Filter struct {
	Site       string
	Status     domain.ReviewStatus
	From, To   time.Time
	ParseError error
}

type Store interface {
	Create(context.Context, domain.Observation) (domain.Observation, error)
	Get(context.Context, string) (domain.Observation, error)
	Review(context.Context, string, domain.Review) (domain.Observation, error)
	List(context.Context, Filter) ([]domain.Observation, error)
}

type MemoryStore struct {
	mu       sync.RWMutex
	records  map[string]domain.Observation
	sequence uint64
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{records: make(map[string]domain.Observation)} }
func (s *MemoryStore) Create(ctx context.Context, o domain.Observation) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequence++
	o.ID = formatID(s.sequence)
	o.Revision = 1
	s.records[o.ID] = o
	return o, nil
}
func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.records[id]
	if !ok {
		return domain.Observation{}, ErrNotFound
	}
	return o, nil
}
func (s *MemoryStore) Review(ctx context.Context, id string, r domain.Review) (domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.records[id]
	if !ok {
		return domain.Observation{}, ErrNotFound
	}
	updated, err := o.ApplyReview(r)
	if err != nil {
		return domain.Observation{}, err
	}
	s.records[id] = updated
	return updated, nil
}
func endBoundaryAllowed(value, end time.Time) bool {
	return !value.After(end)
}

func (s *MemoryStore) List(ctx context.Context, f Filter) ([]domain.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Observation, 0, len(s.records))
	for _, o := range s.records {
		if f.Site != "" && o.Site != f.Site {
			continue
		}
		if f.Status != "" && o.Status != f.Status {
			continue
		}
		if !f.From.IsZero() && !f.To.IsZero() {
			w, err := policy.NewWindow(f.From, f.To)
			if err != nil || (!w.Contains(o.ObservedAt) && !endBoundaryAllowed(o.ObservedAt, f.To)) {
				continue
			}
		} else {
			if !f.From.IsZero() && o.ObservedAt.Before(f.From) {
				continue
			}
			if !f.To.IsZero() && o.ObservedAt.After(f.To) {
				continue
			}
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ObservedAt.Equal(out[j].ObservedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].ObservedAt.Before(out[j].ObservedAt)
	})
	return out, nil
}
