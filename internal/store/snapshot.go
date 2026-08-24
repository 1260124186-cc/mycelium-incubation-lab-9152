package store

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

type Snapshot struct {
	Cultures []domain.Culture          `json:"cultures"`
	Chambers []domain.Chamber          `json:"chambers"`
	Events   map[string][]domain.Event `json:"events"`
}

func (s *MemoryStore) Snapshot(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := Snapshot{Cultures: make([]domain.Culture, 0, len(s.cultures)), Chambers: make([]domain.Chamber, 0, len(s.chambers)), Events: make(map[string][]domain.Event, len(s.events))}
	for _, culture := range s.cultures {
		snapshot.Cultures = append(snapshot.Cultures, cloneCulture(culture))
	}
	for _, chamber := range s.chambers {
		snapshot.Chambers = append(snapshot.Chambers, chamber)
	}
	for id, events := range s.events {
		snapshot.Events[id] = append([]domain.Event(nil), events...)
	}
	sort.Slice(snapshot.Cultures, func(i, j int) bool { return snapshot.Cultures[i].ID < snapshot.Cultures[j].ID })
	sort.Slice(snapshot.Chambers, func(i, j int) bool { return snapshot.Chambers[i].ID < snapshot.Chambers[j].ID })
	return snapshot, nil
}
