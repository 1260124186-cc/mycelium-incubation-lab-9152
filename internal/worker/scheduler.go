package worker

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sync"
)

type Scheduler struct {
	mu      sync.Mutex
	pending map[string]domain.Event
}

func NewScheduler() *Scheduler { return &Scheduler{pending: map[string]domain.Event{}} }
func (s *Scheduler) Schedule(event domain.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[event.CultureID] = event
}
func (s *Scheduler) Cancel(id string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.pending, id) }
func (s *Scheduler) Drain(ctx context.Context) ([]domain.Event, error) {
	// A flush must not consume the queue when the maintenance worker has been
	// cancelled. Returning the context error before taking the lock leaves the
	// pending entries intact so a subsequent flush can still deliver them.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	events := make([]domain.Event, 0, len(s.pending))
	for id, event := range s.pending {
		events = append(events, event)
		delete(s.pending, id)
	}
	return events, nil
}
func (s *Scheduler) Pending(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.pending[id]
	return ok
}
