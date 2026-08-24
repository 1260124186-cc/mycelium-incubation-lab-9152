package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"time"
)

type EnvironmentInput struct {
	CapturedAt    time.Time `json:"captured_at"`
	Temperature   float64   `json:"temperature"`
	Humidity      float64   `json:"humidity"`
	CO2           float64   `json:"co2"`
	Airflow       float64   `json:"airflow"`
	Contamination float64   `json:"contamination"`
	Source        string    `json:"source"`
}

type EnvironmentReport struct {
	Culture  domain.Culture                `json:"culture"`
	Policy   domain.EnvironmentPolicy      `json:"policy"`
	Latest   *domain.EnvironmentAssessment `json:"latest,omitempty"`
	Window   domain.EnvironmentWindow      `json:"window"`
	Plan     domain.ActionPlan             `json:"plan"`
	Forecast domain.IncubationForecast     `json:"forecast"`
	Recent   []domain.EnvironmentReading   `json:"recent"`
}

func (s *Service) RecordEnvironment(ctx context.Context, id string, input EnvironmentInput) (domain.EnvironmentAssessment, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return domain.EnvironmentAssessment{}, err
	}
	reading := domain.EnvironmentReading{CultureID: id, CapturedAt: input.CapturedAt, Temperature: input.Temperature, Humidity: input.Humidity, CO2: input.CO2, Airflow: input.Airflow, Contamination: input.Contamination, Source: input.Source}.WithDefaults(s.now())
	if err := reading.Validate(); err != nil {
		return domain.EnvironmentAssessment{}, err
	}
	if err := s.store.PutEnvironmentReading(ctx, reading); err != nil {
		return domain.EnvironmentAssessment{}, err
	}
	s.reportCache.Invalidate(id)
	assessment := domain.AssessEnvironment(reading, domain.DefaultEnvironmentPolicy(culture.Protocol))
	return assessment, nil
}

func (s *Service) EnvironmentReport(ctx context.Context, id string) (EnvironmentReport, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return EnvironmentReport{}, err
	}
	readings, err := s.store.EnvironmentReadings(ctx, id)
	if err != nil {
		return EnvironmentReport{}, err
	}
	pending := s.reportCache.Pending(id)
	policy := domain.DefaultEnvironmentPolicy(culture.Protocol)
	if pending && len(readings) == 0 {
		return EnvironmentReport{}, domain.EnvironmentEvidencePendingError{CultureID: id}
	}
	if pending {
		s.reportCache.Invalidate(id)
	}
	if len(readings) == 0 {
		s.reportCache.MarkPending(id)
		return EnvironmentReport{}, domain.EnvironmentEvidencePendingError{CultureID: id}
	}
	window := domain.BuildEnvironmentWindow(readings, policy)
	report := EnvironmentReport{Culture: culture, Policy: policy, Window: window, Forecast: domain.ForecastCulture(culture), Recent: domain.SelectRecentReadings(readings, 5)}
	if len(readings) > 0 {
		latestReading := readings[len(readings)-1]
		latest := domain.AssessEnvironment(latestReading, policy)
		report.Latest = &latest
		report.Plan = domain.BuildActionPlan(culture, latest, s.now())
	} else {
		empty := domain.EnvironmentAssessment{CultureID: id, Stable: false, Safe: true, Score: 0, Attention: []string{"record an environmental reading before planning the next adjustment"}}
		report.Plan = domain.BuildActionPlan(culture, empty, s.now())
	}
	return report, nil
}

func (s *Service) EnvironmentAllowsAdvance(ctx context.Context, id string) (bool, string, error) {
	culture, err := s.store.Culture(ctx, id)
	if err != nil {
		return false, "", err
	}
	readings, err := s.store.EnvironmentReadings(ctx, id)
	if err != nil {
		return false, "", err
	}
	policy := domain.DefaultEnvironmentPolicy(culture.Protocol)
	if len(readings) < policy.RequiredSamples {
		return false, "not enough environmental readings", nil
	}
	if !domain.EnvironmentStable(domain.SelectRecentReadings(readings, policy.RequiredSamples), policy) {
		return false, "recent environmental readings are not stable", nil
	}
	return true, "environmental evidence is stable", nil
}

func (s *Service) EnvironmentAttention(ctx context.Context, id string) ([]string, error) {
	report, err := s.EnvironmentReport(ctx, id)
	if err != nil {
		return nil, err
	}
	if report.Latest == nil {
		return []string{"record an environmental reading"}, nil
	}
	return append([]string(nil), report.Latest.Attention...), nil
}

func (s *Service) EnvironmentStable(ctx context.Context, id string) (bool, error) {
	allowed, _, err := s.EnvironmentAllowsAdvance(ctx, id)
	return allowed, err
}
