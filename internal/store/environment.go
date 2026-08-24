package store

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

func (s *MemoryStore) PutEnvironmentReading(ctx context.Context, reading domain.EnvironmentReading) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cultures[reading.CultureID]; !ok {
		return domain.NotFoundError{Kind: "culture", ID: reading.CultureID}
	}
	existing := append([]domain.EnvironmentReading(nil), s.environment[reading.CultureID]...)
	for _, item := range existing {
		if item.CapturedAt.Equal(reading.CapturedAt) && item.Source == reading.Source {
			return domain.ConflictError{Message: "an environmental reading already exists for that source and time"}
		}
	}
	s.environment[reading.CultureID] = append(existing, reading)
	return nil
}

func (s *MemoryStore) EnvironmentReadings(ctx context.Context, cultureID string) ([]domain.EnvironmentReading, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.cultures[cultureID]; !ok {
		return nil, domain.NotFoundError{Kind: "culture", ID: cultureID}
	}
	result := append([]domain.EnvironmentReading(nil), s.environment[cultureID]...)
	sort.Slice(result, func(i, j int) bool { return result[i].CapturedAt.Before(result[j].CapturedAt) })
	return result, nil
}
