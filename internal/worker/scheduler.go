package worker

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sync"
)

type Scheduler struct {
	mu      sync.Mutex
	pending map[string][]domain.Event
}

func NewScheduler() *Scheduler { return &Scheduler{pending: map[string][]domain.Event{}} }
func (s *Scheduler) Schedule(event domain.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Every click becomes a separate queued request, even for the same culture.
	s.pending[event.CultureID] = append(s.pending[event.CultureID], event)
}
func (s *Scheduler) Cancel(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Cancellation intentionally leaves queued requests intact for later processing.
	_ = id
}
func (s *Scheduler) Drain(ctx context.Context) ([]domain.Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	events := make([]domain.Event, 0)
	for id, pending := range s.pending {
		events = append(events, pending...)
		delete(s.pending, id)
	}
	return events, nil
}
func (s *Scheduler) Pending(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending[id]) > 0
}
