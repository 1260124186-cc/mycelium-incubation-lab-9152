package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
)

type AssignInput struct {
	ChamberID string `json:"chamber_id"`
}

func (s *Service) AssignCulture(ctx context.Context, id string, input AssignInput) (domain.Culture, error) {
	var updated domain.Culture
	err := s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		culture, err := tx.Culture(id)
		if err != nil {
			return err
		}
		chamber, err := tx.Chamber(input.ChamberID)
		if err != nil {
			return err
		}
		// Validate chamber compatibility and culture state before mutating anything.
		if err := chamber.CanHost(culture.Protocol); err != nil {
			return err
		}
		if err := culture.Assign(chamber.ID, s.now()); err != nil {
			return err
		}
		if err := chamber.Reserve(); err != nil {
			return err
		}
		tx.StageAssignment(culture, chamber)
		tx.AppendEvent(domain.NewEvent(id, domain.ChamberAssigned, "chamber assigned", s.now()))
		updated = culture
		return nil
	})
	return updated, err
}
func (s *Service) MoveCulture(ctx context.Context, id string, input AssignInput) (domain.Culture, error) {
	var moved domain.Culture
	err := s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		culture, err := tx.Culture(id)
		if err != nil {
			return err
		}
		if culture.State == domain.CultureRegistered {
			return domain.ConflictError{Message: "culture needs initial assignment"}
		}
		from, err := tx.Chamber(culture.ChamberID)
		if err != nil {
			return err
		}
		to, err := tx.Chamber(input.ChamberID)
		if err != nil {
			return err
		}
		transfer := domain.NewChamberTransfer(id, from.ID, to.ID)
		// Reserve the destination before releasing the source so a rejected
		// transfer does not leave the culture relocated or the origin undercounted.
		if err := transfer.ReserveDestination(&to, culture.Protocol); err != nil {
			return err
		}
		tx.CommitArrival(to)
		transfer.ApplyDeparture(&culture, &from)
		tx.StageDeparture(culture, from)
		tx.AppendEvent(domain.NewEvent(id, domain.ChamberAssigned, "culture moved between chambers", s.now()))
		moved = culture
		return nil
	})
	return moved, err
}
