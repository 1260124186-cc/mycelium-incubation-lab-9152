package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
	"strings"
)

type RegisterInput struct {
	Species  string `json:"species"`
	Protocol string `json:"protocol"`
}

func (s *Service) RegisterCulture(ctx context.Context, input RegisterInput) (domain.Culture, error) {
	if err := s.EnsureContext(ctx); err != nil {
		return domain.Culture{}, err
	}
	protocol, err := domain.ProtocolByName(strings.TrimSpace(input.Protocol))
	if err != nil {
		return domain.Culture{}, err
	}
	culture, err := domain.NewCulture(s.nextID(), input.Species, protocol, s.now())
	if err != nil {
		return domain.Culture{}, err
	}
	err = s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		tx.PutCulture(culture)
		if err := tx.AppendEvent(domain.NewEvent(culture.ID, domain.EventCultureRegistered, "culture registered", s.now())); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return domain.Culture{}, err
	}
	return culture, nil
}
func (s *Service) RegisterWithID(ctx context.Context, id string, input RegisterInput) (domain.Culture, error) {
	protocol, err := domain.ProtocolByName(input.Protocol)
	if err != nil {
		return domain.Culture{}, err
	}
	culture, err := domain.NewCulture(id, input.Species, protocol, s.now())
	if err != nil {
		return domain.Culture{}, err
	}
	err = s.store.WithWrite(ctx, func(tx *store.MemoryTransaction) error {
		tx.PutCulture(culture)
		if err := tx.AppendEvent(domain.NewEvent(culture.ID, domain.EventCultureRegistered, "seed culture registered", s.now())); err != nil {
			return err
		}
		return nil
	})
	return culture, err
}
