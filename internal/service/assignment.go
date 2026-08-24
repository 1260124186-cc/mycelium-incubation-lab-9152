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
		if err := chamber.CanHost(culture.Protocol); err != nil {
			return err
		}
		if err := culture.Assign(chamber.ID, s.now()); err != nil {
			return err
		}
		if err := chamber.Reserve(); err != nil {
			return err
		}
		tx.PutCulture(culture)
		tx.PutChamber(chamber)
		if err := tx.AppendEvent(domain.NewEvent(id, domain.ChamberAssigned, "chamber assigned", s.now())); err != nil {
			return err
		}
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
		if err := to.CanHost(culture.Protocol); err != nil {
			return err
		}
		from.Release()
		if err := to.Reserve(); err != nil {
			return err
		}
		culture.ChamberID = to.ID
		tx.PutChamber(from)
		tx.PutChamber(to)
		tx.PutCulture(culture)
		if err := tx.AppendEvent(domain.NewEvent(id, domain.ChamberAssigned, "culture moved between chambers", s.now())); err != nil {
			return err
		}
		moved = culture
		return nil
	})
	return moved, err
}
