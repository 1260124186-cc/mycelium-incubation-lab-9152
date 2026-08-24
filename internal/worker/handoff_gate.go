package worker

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sync"
)

// HandoffGate serializes preparation of the handoff packet for each culture.
type HandoffGate struct {
	mu     sync.Mutex
	active map[string]bool
}

func NewHandoffGate() *HandoffGate {
	return &HandoffGate{active: map[string]bool{}}
}

func (g *HandoffGate) Acquire(ctx context.Context, id string) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active[id] {
		return nil, domain.HandoffBusyError{CultureID: id}
	}
	g.active[id] = true
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		delete(g.active, id)
	}, nil
}
