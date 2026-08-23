package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

type CultureReport struct {
	Culture              domain.Culture            `json:"culture"`
	DisplayState         string                    `json:"display_state"`
	Trend                string                    `json:"trend"`
	Window               domain.ObservationWindow  `json:"observation_window"`
	Readiness            domain.ReadinessChecklist `json:"readiness"`
	Events               domain.EventSummary       `json:"events"`
	LatestEvent          *domain.Event             `json:"latest_event,omitempty"`
	CanTransitionToReady bool                      `json:"can_transition_to_ready"`
}

type LabReport struct {
	Overview        any      `json:"overview"`
	CultureIDs      []string `json:"culture_ids"`
	ReadyEvents     int      `json:"ready_events"`
	PendingAdvances []string `json:"pending_advances"`
}

func (s *Service) CultureReport(ctx context.Context, id string) (CultureReport, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return CultureReport{}, err
	}
	events, err := s.store.Events(ctx, id)
	if err != nil {
		return CultureReport{}, err
	}
	trend, err := s.ObservationTrend(ctx, id)
	if err != nil {
		return CultureReport{}, err
	}
	report := CultureReport{
		Culture:              culture,
		DisplayState:         domain.DisplayState(culture.State),
		Trend:                trend,
		Window:               domain.BuildObservationWindow(domain.OrderedObservations(culture.Observations), culture.Protocol.MinimumCoverage),
		Readiness:            domain.BuildReadinessChecklist(culture),
		Events:               domain.SummarizeEvents(events),
		CanTransitionToReady: domain.CanTransition(culture.State, domain.CultureReady),
	}
	if latest, ok := domain.LatestEvent(events); ok {
		report.LatestEvent = &latest
	}
	return report, nil
}

func (s *Service) LabReport(ctx context.Context) (LabReport, error) {
	overview, err := s.store.Overview(ctx)
	if err != nil {
		return LabReport{}, err
	}
	ids, err := s.store.CultureIDs(ctx)
	if err != nil {
		return LabReport{}, err
	}
	ready, err := s.store.EventsByType(ctx, domain.EventCultureReady)
	if err != nil {
		return LabReport{}, err
	}
	pending := make([]string, 0)
	for _, id := range ids {
		if !s.SchedulerPending(id) {
			continue
		}
		culture, err := s.store.Culture(ctx, id)
		if err != nil {
			continue
		}
		// A pending request for a culture that has already reached a terminal
		// state (or otherwise cannot advance) is stale. Drop it from the
		// scheduler so finished batches no longer show as pending.
		if culture.State != domain.CultureAssigned && culture.State != domain.CultureIncubating {
			s.scheduler.Cancel(id)
			continue
		}
		pending = append(pending, id)
	}
	sort.Strings(pending)
	return LabReport{Overview: overview, CultureIDs: ids, ReadyEvents: len(ready), PendingAdvances: pending}, nil
}

func (s *Service) MoveIfNeeded(ctx context.Context, id, chamberID string) (domain.Culture, error) {
	current, err := s.store.Culture(ctx, id)
	if err != nil {
		return domain.Culture{}, err
	}
	if current.ChamberID == chamberID {
		return current, nil
	}
	return s.MoveCulture(ctx, id, AssignInput{ChamberID: chamberID})
}

func (s *Service) ScheduleAndFlush(ctx context.Context, id string) (domain.Culture, error) {
	if err := s.RequestAdvance(ctx, id); err != nil {
		return domain.Culture{}, err
	}
	if err := s.FlushAdvanceRequests(ctx); err != nil {
		return domain.Culture{}, err
	}
	return s.store.Culture(ctx, id)
}

func (s *Service) ValidateAll(ctx context.Context) error {
	cultures, err := s.store.Cultures(ctx)
	if err != nil {
		return err
	}
	for _, culture := range cultures {
		if err := s.ValidateCulture(ctx, culture.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ChamberLoad(ctx context.Context, id string) (int, error) {
	return s.store.CountByChamber(ctx, id)
}

func (s *Service) RegisteredCultures(ctx context.Context) ([]domain.Culture, error) {
	return s.store.CulturesByState(ctx, domain.CultureRegistered)
}

func (s *Service) ReleaseDecision(ctx context.Context, id string) (bool, string, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return false, "", err
	}
	if s.collector.NeedsHold(culture) {
		return false, "stable observations are incomplete", nil
	}
	return s.CanRelease(ctx, id)
}
