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
	summary := domain.BuildReleaseSummary(culture, s.now())
	if s.readinessLedger.Blocked(id) {
		return domain.HoldReleaseSummary(summary, "handoff remains blocked by an earlier readiness review"), nil
	}
	if culture.State != domain.CultureReady {
		s.readinessLedger.MarkBlocked(id)
		return domain.HoldReleaseSummary(summary, "handoff waits for final culture readiness"), nil
	}
	return summary, nil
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
