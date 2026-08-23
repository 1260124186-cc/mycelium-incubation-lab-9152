package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
	"fmt"
)

func (s *Service) AdvanceCycle(ctx context.Context, id string) (domain.Culture, error) {
	var updated domain.Culture
	err := s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		culture, err := tx.Culture(id)
		if err != nil {
			return err
		}
		if err := culture.Advance(s.now()); err != nil {
			return err
		}
		eventType := domain.CycleAdvanced
		detail := "cycle advanced"
		if culture.State == domain.CultureReady {
			eventType = domain.EventCultureReady
			detail = "culture meets handoff rules"
		} else if culture.State == domain.CultureHeld {
			eventType = domain.EventCultureHeld
			detail = "culture needs review"
		}
		tx.PutCulture(culture)
		tx.AppendEvent(domain.NewEvent(id, eventType, detail, s.now()))
		updated = culture
		return nil
	})
	if err != nil {
		return updated, err
	}
	// A manual advance supersedes any previously queued (automatic) request for
	// the same culture so the batch is not advanced a second time when the
	// scheduler next drains.
	s.scheduler.Cancel(id)
	return updated, nil
}
func (s *Service) RequestAdvance(ctx context.Context, id string) error {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return err
	}
	// Only cultures that can still be advanced may enter the queue. This keeps
	// terminal batches (ready/held) and not-yet-assigned batches from being
	// reported as having a pending advance request.
	if culture.State != domain.CultureAssigned && culture.State != domain.CultureIncubating {
		return domain.ConflictError{Message: "culture cannot be advanced from current state"}
	}
	// A queued request must be immediately actionable: the next cycle already
	// needs an observation on file. This makes any conflict observed when the
	// request is later drained unambiguously mean the request is stale (the
	// batch was advanced in the meantime) rather than "not ready yet".
	next := culture.CurrentCycle + 1
	if !culture.HasObservation(next) {
		return domain.ConflictError{Message: fmt.Sprintf("cycle %d needs an observation before advance", next)}
	}
	s.scheduler.Schedule(domain.NewAdvanceRequest(id, s.now()))
	return nil
}
func (s *Service) FlushAdvanceRequests(ctx context.Context) error {
	events, err := s.scheduler.Drain(ctx)
	if err != nil {
		return err
	}
	for _, event := range events {
		if _, err := s.AdvanceCycle(ctx, event.CultureID); err != nil {
			// A queued request may become stale if the batch was advanced
			// manually or reached a terminal state after it was queued. Such
			// conflicts are expected lifecycle transitions; drop the stale
			// request and keep processing the rest instead of leaving the
			// queue stuck or re-applying an outdated advance.
			if domain.IsConflict(err) {
				continue
			}
			return err
		}
	}
	return nil
}
