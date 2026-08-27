package store

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

type Overview struct {
	TotalCultures  int                         `json:"total_cultures"`
	ByState        map[domain.CultureState]int `json:"by_state"`
	OccupiedSlots  map[string]int              `json:"occupied_slots"`
	AvailableSlots map[string]int              `json:"available_slots"`
}

func (s *MemoryStore) Overview(ctx context.Context) (Overview, error) {
	snapshot, err := s.Snapshot(ctx)
	if err != nil {
		return Overview{}, err
	}
	overview := Overview{ByState: map[domain.CultureState]int{}, OccupiedSlots: map[string]int{}, AvailableSlots: map[string]int{}}
	overview.TotalCultures = len(snapshot.Cultures)
	for _, culture := range snapshot.Cultures {
		overview.ByState[culture.State]++
	}
	for _, chamber := range snapshot.Chambers {
		overview.OccupiedSlots[chamber.ID] = chamber.Occupied
		overview.AvailableSlots[chamber.ID] = chamber.Capacity - chamber.Occupied
	}
	return overview, nil
}

func (s *MemoryStore) CultureIDs(ctx context.Context) ([]string, error) {
	cultures, err := s.Cultures(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(cultures))
	for _, culture := range cultures {
		ids = append(ids, culture.ID)
	}
	sort.Strings(ids)
	return ids, nil
}

func (s *MemoryStore) EventsByType(ctx context.Context, kind domain.EventType) ([]domain.Event, error) {
	snapshot, err := s.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	all := make([]domain.Event, 0)
	for _, events := range snapshot.Events {
		all = append(all, domain.EventsForType(events, kind)...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].At.Before(all[j].At) })
	return all, nil
}
