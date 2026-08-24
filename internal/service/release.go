package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
)

func (s *Service) ReleaseSummary(ctx context.Context, id string) (domain.ReleaseSummary, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return domain.ReleaseSummary{}, err
	}
	release, err := s.handoff.Acquire(ctx, id)
	if err != nil {
		return domain.ReleaseSummary{}, err
	}
	defer release()
	if !culture.HandoffPrepared() {
		return domain.ReleaseSummary{}, domain.HandoffPreparationError{CultureID: id}
	}
	return domain.BuildReleaseSummary(culture, s.now()), nil
}
func (s *Service) CultureEvents(ctx context.Context, id string) ([]domain.Event, error) {
	return s.store.Events(ctx, id)
}
func (s *Service) ListCultures(ctx context.Context) ([]domain.Culture, error) {
	return s.store.Cultures(ctx)
}
func (s *Service) ListChambers(ctx context.Context) ([]domain.Chamber, error) {
	return s.store.Chambers(ctx)
}
