package store

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sync"
)

type MemoryStore struct {
	mu          sync.RWMutex
	cultures    map[string]domain.Culture
	chambers    map[string]domain.Chamber
	events      map[string][]domain.Event
	environment map[string][]domain.EnvironmentReading
}

func NewMemoryStore(chambers []domain.Chamber) *MemoryStore {
	indexed := make(map[string]domain.Chamber, len(chambers))
	for _, chamber := range chambers {
		indexed[chamber.ID] = chamber
	}
	return &MemoryStore{cultures: map[string]domain.Culture{}, chambers: indexed, events: map[string][]domain.Event{}, environment: map[string][]domain.EnvironmentReading{}}
}
func (s *MemoryStore) WithWrite(ctx context.Context, operation func(*MemoryTransaction) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return operation(&MemoryTransaction{store: s})
}
func (s *MemoryStore) Culture(ctx context.Context, id string) (domain.Culture, error) {
	if err := ctx.Err(); err != nil {
		return domain.Culture{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	culture, ok := s.cultures[id]
	if !ok {
		return domain.Culture{}, domain.NotFoundError{Kind: "culture", ID: id}
	}
	return cloneCulture(culture), nil
}
func (s *MemoryStore) Cultures(ctx context.Context) ([]domain.Culture, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.Culture, 0, len(s.cultures))
	for _, culture := range s.cultures {
		result = append(result, cloneCulture(culture))
	}
	return result, nil
}
func (s *MemoryStore) Events(ctx context.Context, id string) ([]domain.Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	events := append([]domain.Event(nil), s.events[id]...)
	return events, nil
}
func cloneCulture(source domain.Culture) domain.Culture {
	result := source
	result.Observations = append([]domain.Observation(nil), source.Observations...)
	return result
}

type MemoryTransaction struct{ store *MemoryStore }

func (tx *MemoryTransaction) Culture(id string) (domain.Culture, error) {
	culture, ok := tx.store.cultures[id]
	if !ok {
		return domain.Culture{}, domain.NotFoundError{Kind: "culture", ID: id}
	}
	return cloneCulture(culture), nil
}
func (tx *MemoryTransaction) PutCulture(culture domain.Culture) {
	tx.store.cultures[culture.ID] = cloneCulture(culture)
}
func (tx *MemoryTransaction) Chamber(id string) (domain.Chamber, error) {
	chamber, ok := tx.store.chambers[id]
	if !ok {
		return domain.Chamber{}, domain.NotFoundError{Kind: "chamber", ID: id}
	}
	return chamber, nil
}
func (tx *MemoryTransaction) PutChamber(chamber domain.Chamber) {
	tx.store.chambers[chamber.ID] = chamber
}
func (tx *MemoryTransaction) StageAssignment(culture domain.Culture, chamber domain.Chamber) {
	tx.PutCulture(culture)
	tx.PutChamber(chamber)
}

func (tx *MemoryTransaction) StageDeparture(culture domain.Culture, chamber domain.Chamber) {
	tx.PutCulture(culture)
	tx.PutChamber(chamber)
}

func (tx *MemoryTransaction) CommitArrival(chamber domain.Chamber) {
	tx.PutChamber(chamber)
}

func (tx *MemoryTransaction) AppendEvent(event domain.Event) {
	tx.store.events[event.CultureID] = append(tx.store.events[event.CultureID], event)
}
