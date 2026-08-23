package store

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

func (s *MemoryStore) CulturesByState(ctx context.Context, state domain.CultureState) ([]domain.Culture, error) {
	all, err := s.Cultures(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]domain.Culture, 0)
	for _, culture := range all {
		if culture.State == state {
			filtered = append(filtered, culture)
		}
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].CreatedAt.Before(filtered[j].CreatedAt) })
	return filtered, nil
}
func (s *MemoryStore) Chamber(ctx context.Context, id string) (domain.Chamber, error) {
	if err := ctx.Err(); err != nil {
		return domain.Chamber{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	chamber, ok := s.chambers[id]
	if !ok {
		return domain.Chamber{}, domain.NotFoundError{Kind: "chamber", ID: id}
	}
	return chamber, nil
}
func (s *MemoryStore) Chambers(ctx context.Context) ([]domain.Chamber, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Chamber, 0, len(s.chambers))
	for _, chamber := range s.chambers {
		out = append(out, chamber)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func (s *MemoryStore) CountByChamber(ctx context.Context, id string) (int, error) {
	cultures, err := s.Cultures(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, culture := range cultures {
		if culture.ChamberID == id && !domain.IsTerminal(culture.State) {
			count++
		}
	}
	return count, nil
}
