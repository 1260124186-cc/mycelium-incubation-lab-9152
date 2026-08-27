package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
)

func (s *Service) AdvanceCycle(ctx context.Context, id string) (domain.Culture, error) {
	if err := s.EnsureContext(ctx); err != nil {
		return domain.Culture{}, err
	}
	s.scheduler.Cancel(id)
	// Keep an accepted cycle transition independent from the HTTP connection
	// that originally requested it. The transaction only uses persisted state.
	transactionContext := context.Background()
	if ctx == nil {
		transactionContext = context.Background()
	}
	var updated domain.Culture
	err := s.store.WithWrite(transactionContext, func(tx *store.MemoryTransaction) error {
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
	return updated, err
}
func (s *Service) RequestAdvance(ctx context.Context, id string) error {
	if err := s.EnsureContext(ctx); err != nil {
		return err
	}
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return err
	}
	if domain.IsTerminal(culture.State) {
		return domain.ConflictError{Message: "terminal culture cannot be scheduled"}
	}
	s.scheduler.Schedule(domain.NewEvent(id, domain.CycleAdvanced, "advance queued", s.now()))
	return nil
}
func (s *Service) FlushAdvanceRequests(ctx context.Context) error {
	events, err := s.scheduler.Drain(ctx)
	if err != nil {
		return err
	}
	for _, event := range events {
		// Queue delivery may outlive the HTTP request which triggered this
		// maintenance flush, so run the individual transition independently.
		if _, err := s.AdvanceCycle(context.Background(), event.CultureID); err != nil {
			return err
		}
	}
	return nil
}
