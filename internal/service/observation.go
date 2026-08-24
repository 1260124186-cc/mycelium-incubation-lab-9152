package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
)

type ObserveInput struct {
	Cycle    int             `json:"cycle"`
	Coverage int             `json:"coverage"`
	Moisture domain.Moisture `json:"moisture"`
	Note     string          `json:"note"`
}

func (s *Service) RecordObservation(ctx context.Context, id string, input ObserveInput) (domain.Culture, error) {
	var updated domain.Culture
	err := s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		culture, err := tx.Culture(id)
		if err != nil {
			return err
		}
		observation := domain.Observation{CultureID: id, Cycle: input.Cycle, Coverage: input.Coverage, Moisture: input.Moisture, Note: input.Note}
		if err := culture.Record(observation, s.now()); err != nil {
			return err
		}
		culture.StableStreak = s.collector.StableStreak(culture.Observations, culture.Protocol.MinimumCoverage)
		// Persist the audit evidence first. If the audit journal rejects the
		// observation, the culture lifecycle (observation, cycle occupancy, and
		// stable streak) must remain untouched so the same cycle can be recorded
		// again without leaving phantom evidence behind.
		if err := tx.AppendEvent(domain.NewEvent(id, domain.ObservationRecorded, observation.Summary()+"; "+observation.Note, s.now())); err != nil {
			return err
		}
		tx.PutCulture(culture)
		updated = culture
		return nil
	})
	return updated, err
}
func (s *Service) LatestObservation(ctx context.Context, id string) (domain.Observation, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return domain.Observation{}, err
	}
	observation, ok := culture.LatestObservation()
	if !ok {
		return domain.Observation{}, domain.NotFoundError{Kind: "observation", ID: id}
	}
	return observation, nil
}
