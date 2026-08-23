package storage

import (
	"context"
	"encoding/json"
	"example.com/canopy-call/internal/domain"
)

func (s *MemoryStore) Snapshot(ctx context.Context) ([]byte, error) {
	rows, err := s.List(ctx, Filter{})
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		_, err = decodeObservation(data)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}
func decodeObservation(data []byte) (domain.Observation, error) {
	var o domain.Observation
	err := json.Unmarshal(data, &o)
	return o, err
}
