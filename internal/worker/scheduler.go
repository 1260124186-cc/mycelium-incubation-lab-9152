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
	// Coalesce duplicate requests: a culture only ever has one outstanding
	// advance request queued. Repeated clicks replace (or equivalently merge
	// into) the existing request so the same batch is never advanced twice.
	s.pending[event.CultureID] = []domain.Event{event}
}
func (s *Scheduler) Cancel(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Cancellation removes the queued request so it cannot be processed later.
	delete(s.pending, id)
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
