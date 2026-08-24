package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
)

func (s *Service) AdvanceCycle(ctx context.Context, id string) (domain.Culture, error) {
	s.scheduler.Cancel(id)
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
		if err := tx.AppendEvent(domain.NewEvent(id, eventType, detail, s.now())); err != nil {
			return err
		}
		updated = culture
		return nil
	})
	return updated, err
}
func (s *Service) RequestAdvance(ctx context.Context, id string) error {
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
		if _, err := s.AdvanceCycle(ctx, event.CultureID); err != nil {
			return err
		}
	}
	return nil
}
