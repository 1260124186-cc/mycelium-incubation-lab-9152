package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/store"
	"example.com/mycelium-incubation-lab/internal/worker"
	"sync"
	"time"
)

type Clock func() time.Time
type Service struct {
	store     *store.MemoryStore
	clock     Clock
	scheduler *worker.Scheduler
	collector worker.StabilityCollector
	ids       *idSequence
	mu        sync.Mutex
}
type idSequence struct{ next int }

func New(st *store.MemoryStore, clock Clock) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{store: st, clock: clock, scheduler: worker.NewScheduler(), ids: &idSequence{next: 1}}
}
func (s *Service) now() time.Time { return s.clock().UTC() }
func (s *Service) nextID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.ids.next
	s.ids.next++
	return "culture-" + formatID(id)
}
func formatID(value int) string {
	if value < 10 {
		return "00" + digit(value)
	}
	if value < 100 {
		return "0" + digit(value/10) + digit(value%10)
	}
	return digit(value/100) + digit((value/10)%10) + digit(value%10)
}
func digit(value int) string                       { return string(rune('0' + value)) }
func (s *Service) SchedulerPending(id string) bool { return s.scheduler.Pending(id) }
func (s *Service) EnsureContext(ctx context.Context) error {
	// Guard scheduling and mutation entry points against a cancelled request
	// context. A cancelled caller must not enqueue work or trigger lifecycle
	// transitions, so the context error is surfaced instead of being treated as
	// a non-fatal signal. Background maintenance work uses a detached context
	// and is therefore unaffected.
	if ctx == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
