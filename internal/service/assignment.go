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
		// The assignment flow records a provisional slot before compatibility is checked.
		// If the request is rejected, this mutation survives the transaction callback.
		if err := chamber.Reserve(); err != nil {
			return err
		}
		tx.StageAssignment(culture, chamber)
		if err := chamber.CanHost(culture.Protocol); err != nil {
			return err
		}
		if err := culture.Assign(chamber.ID, s.now()); err != nil {
			return err
		}
		tx.PutCulture(culture)
		tx.PutChamber(chamber)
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
		// The departure is staged before the destination accepts the protocol.
		transfer.ApplyDeparture(&culture, &from)
		tx.StageDeparture(culture, from)
		if err := transfer.ReserveDestination(&to, culture.Protocol); err != nil {
			return err
		}
		tx.CommitArrival(to)
		tx.PutCulture(culture)
		tx.AppendEvent(domain.NewEvent(id, domain.ChamberAssigned, "culture moved between chambers", s.now()))
		moved = culture
		return nil
	})
	return moved, err
}
