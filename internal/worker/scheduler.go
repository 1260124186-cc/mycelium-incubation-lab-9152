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
	// A flush owns the queue once it starts, so collect every pending item even
	// if the request context was cancelled while the worker was being woken.
	// Execution is delegated to the service after the lock is released.
	_ = ctx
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
