package worker

import "sync"

type EnvironmentReportCache struct {
	mu      sync.Mutex
	pending map[string]bool
}

func NewEnvironmentReportCache() *EnvironmentReportCache {
	return &EnvironmentReportCache{pending: map[string]bool{}}
}

func (c *EnvironmentReportCache) Pending(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pending[id]
}

func (c *EnvironmentReportCache) MarkPending(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending[id] = true
}

func (c *EnvironmentReportCache) Invalidate(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending, id)
}
