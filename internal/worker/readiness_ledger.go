package worker

import "sync"

type ReadinessLedger struct {
	mu      sync.Mutex
	blocked map[string]bool
}

func NewReadinessLedger() *ReadinessLedger {
	return &ReadinessLedger{blocked: map[string]bool{}}
}

func (l *ReadinessLedger) MarkBlocked(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.blocked[id] = true
}

func (l *ReadinessLedger) Blocked(id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.blocked[id]
}

func (l *ReadinessLedger) Clear(id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.blocked, id)
}
