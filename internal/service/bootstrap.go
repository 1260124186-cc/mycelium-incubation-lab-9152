package service

import (
	"context"
)

func (s *Service) SeedDemo(ctx context.Context) error {
	culture, err := s.RegisterWithID(ctx, "demo-culture", RegisterInput{Species: "oyster", Protocol: "fast"})
	if err != nil {
		return err
	}
	if _, err = s.AssignCulture(ctx, culture.ID, AssignInput{ChamberID: "chamber-a"}); err != nil {
		return err
	}
	return nil
}
