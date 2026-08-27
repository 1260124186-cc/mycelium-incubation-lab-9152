package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"strings"
)

func (s *Service) ValidateCulture(ctx context.Context, id string) error {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return err
	}
	if strings.TrimSpace(culture.Species) == "" {
		return domain.ValidationError{Field: "species", Message: "persisted culture has no species"}
	}
	if err := culture.Protocol.Validate(); err != nil {
		return err
	}
	if culture.State != domain.CultureRegistered && culture.ChamberID == "" {
		return domain.ConflictError{Message: "active culture has no chamber"}
	}
	return nil
}
func (s *Service) CanRelease(ctx context.Context, id string) (bool, string, error) {
	summary, err := s.ReleaseSummary(ctx, id)
	if err != nil {
		return false, "", err
	}
	return summary.Eligible, summary.Reason, nil
}
func (s *Service) ObservationTrend(ctx context.Context, id string) (string, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return "", err
	}
	return s.collector.CoverageTrend(culture.Observations), nil
}
