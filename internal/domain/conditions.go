package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type SignalKind string

const (
	SignalTemperature   SignalKind = "temperature"
	SignalHumidity      SignalKind = "humidity"
	SignalCO2           SignalKind = "co2"
	SignalAirflow       SignalKind = "airflow"
	SignalContamination SignalKind = "contamination"
)

type SignalBand string

const (
	BandLow     SignalBand = "low"
	BandTarget  SignalBand = "target"
	BandHigh    SignalBand = "high"
	BandUnknown SignalBand = "unknown"
)

type SignalRange struct {
	Minimum    float64 `json:"minimum"`
	TargetLow  float64 `json:"target_low"`
	TargetHigh float64 `json:"target_high"`
	Maximum    float64 `json:"maximum"`
	Unit       string  `json:"unit"`
}

type EnvironmentPolicy struct {
	Temperature          SignalRange `json:"temperature"`
	Humidity             SignalRange `json:"humidity"`
	CO2                  SignalRange `json:"co2"`
	Airflow              SignalRange `json:"airflow"`
	MaximumContamination float64     `json:"maximum_contamination"`
	RequiredSamples      int         `json:"required_samples"`
}

type EnvironmentReading struct {
	CultureID     string    `json:"culture_id"`
	CapturedAt    time.Time `json:"captured_at"`
	Temperature   float64   `json:"temperature"`
	Humidity      float64   `json:"humidity"`
	CO2           float64   `json:"co2"`
	Airflow       float64   `json:"airflow"`
	Contamination float64   `json:"contamination"`
	Source        string    `json:"source"`
}

type SignalAssessment struct {
	Signal       SignalKind `json:"signal"`
	Value        float64    `json:"value"`
	Band         SignalBand `json:"band"`
	Delta        float64    `json:"delta"`
	Unit         string     `json:"unit"`
	WithinSafety bool       `json:"within_safety"`
	WithinTarget bool       `json:"within_target"`
	Message      string     `json:"message"`
}

type EnvironmentAssessment struct {
	CultureID  string             `json:"culture_id"`
	CapturedAt time.Time          `json:"captured_at"`
	Signals    []SignalAssessment `json:"signals"`
	Stable     bool               `json:"stable"`
	Safe       bool               `json:"safe"`
	Score      int                `json:"score"`
	Attention  []string           `json:"attention"`
}

type EnvironmentWindow struct {
	CultureID          string    `json:"culture_id"`
	StartedAt          time.Time `json:"started_at"`
	EndedAt            time.Time `json:"ended_at"`
	Samples            int       `json:"samples"`
	StableSamples      int       `json:"stable_samples"`
	SafeSamples        int       `json:"safe_samples"`
	AverageTemperature float64   `json:"average_temperature"`
	AverageHumidity    float64   `json:"average_humidity"`
	AverageCO2         float64   `json:"average_co2"`
	AverageAirflow     float64   `json:"average_airflow"`
	PeakContamination  float64   `json:"peak_contamination"`
	Stable             bool      `json:"stable"`
}

func DefaultEnvironmentPolicy(protocol Protocol) EnvironmentPolicy {
	policy := EnvironmentPolicy{
		Temperature:          SignalRange{Minimum: 14, TargetLow: 18, TargetHigh: 24, Maximum: 28, Unit: "celsius"},
		Humidity:             SignalRange{Minimum: 62, TargetLow: 72, TargetHigh: 88, Maximum: 94, Unit: "percent"},
		CO2:                  SignalRange{Minimum: 350, TargetLow: 450, TargetHigh: 1250, Maximum: 1800, Unit: "ppm"},
		Airflow:              SignalRange{Minimum: 0.05, TargetLow: 0.10, TargetHigh: 0.35, Maximum: 0.60, Unit: "mps"},
		MaximumContamination: 2.0,
		RequiredSamples:      protocol.StableObservations,
	}
	if protocol.Name == "fast" {
		policy.Temperature = SignalRange{Minimum: 17, TargetLow: 21, TargetHigh: 26, Maximum: 29, Unit: "celsius"}
		policy.Humidity = SignalRange{Minimum: 68, TargetLow: 78, TargetHigh: 90, Maximum: 95, Unit: "percent"}
	}
	if policy.RequiredSamples < 2 {
		policy.RequiredSamples = 2
	}
	return policy
}

func (r EnvironmentReading) Validate() error {
	if strings.TrimSpace(r.CultureID) == "" {
		return ValidationError{Field: "culture_id", Message: "is required"}
	}
	if r.CapturedAt.IsZero() {
		return ValidationError{Field: "captured_at", Message: "is required"}
	}
	values := []struct {
		field string
		value float64
	}{
		{"temperature", r.Temperature}, {"humidity", r.Humidity}, {"co2", r.CO2}, {"airflow", r.Airflow}, {"contamination", r.Contamination},
	}
	for _, item := range values {
		if math.IsNaN(item.value) || math.IsInf(item.value, 0) {
			return ValidationError{Field: item.field, Message: "must be finite"}
		}
	}
	if r.Humidity < 0 || r.Humidity > 100 {
		return ValidationError{Field: "humidity", Message: "must be between 0 and 100"}
	}
	if r.CO2 < 0 {
		return ValidationError{Field: "co2", Message: "must not be negative"}
	}
	if r.Airflow < 0 {
		return ValidationError{Field: "airflow", Message: "must not be negative"}
	}
	if r.Contamination < 0 || r.Contamination > 100 {
		return ValidationError{Field: "contamination", Message: "must be between 0 and 100"}
	}
	return nil
}

func (r EnvironmentReading) WithDefaults(now time.Time) EnvironmentReading {
	result := r
	result.CultureID = strings.TrimSpace(result.CultureID)
	result.Source = strings.TrimSpace(result.Source)
	if result.Source == "" {
		result.Source = "manual"
	}
	if result.CapturedAt.IsZero() {
		result.CapturedAt = now.UTC()
	} else {
		result.CapturedAt = result.CapturedAt.UTC()
	}
	return result
}

func AssessSignal(kind SignalKind, value float64, r SignalRange) SignalAssessment {
	assessment := SignalAssessment{Signal: kind, Value: value, Unit: r.Unit, WithinSafety: value >= r.Minimum && value <= r.Maximum, WithinTarget: value >= r.TargetLow && value <= r.TargetHigh}
	midpoint := (r.TargetLow + r.TargetHigh) / 2
	assessment.Delta = round2(value - midpoint)
	switch {
	case value < r.Minimum:
		assessment.Band = BandLow
		assessment.Message = fmt.Sprintf("%s is below the safe range", kind)
	case value < r.TargetLow:
		assessment.Band = BandLow
		assessment.Message = fmt.Sprintf("%s is below the target band", kind)
	case value <= r.TargetHigh:
		assessment.Band = BandTarget
		assessment.Message = fmt.Sprintf("%s is in the target band", kind)
	case value <= r.Maximum:
		assessment.Band = BandHigh
		assessment.Message = fmt.Sprintf("%s is above the target band", kind)
	default:
		assessment.Band = BandHigh
		assessment.Message = fmt.Sprintf("%s exceeds the safe range", kind)
	}
	return assessment
}

func AssessEnvironment(reading EnvironmentReading, policy EnvironmentPolicy) EnvironmentAssessment {
	signals := []SignalAssessment{
		AssessSignal(SignalTemperature, reading.Temperature, policy.Temperature),
		AssessSignal(SignalHumidity, reading.Humidity, policy.Humidity),
		AssessSignal(SignalCO2, reading.CO2, policy.CO2),
		AssessSignal(SignalAirflow, reading.Airflow, policy.Airflow),
	}
	contamination := SignalAssessment{Signal: SignalContamination, Value: reading.Contamination, Unit: "percent", WithinSafety: reading.Contamination <= policy.MaximumContamination, WithinTarget: reading.Contamination == 0}
	if reading.Contamination == 0 {
		contamination.Band = BandTarget
		contamination.Message = "no contamination signal"
	} else if reading.Contamination <= policy.MaximumContamination {
		contamination.Band = BandHigh
		contamination.Message = "contamination needs observation"
	} else {
		contamination.Band = BandHigh
		contamination.Message = "contamination exceeds the protocol limit"
	}
	signals = append(signals, contamination)
	result := EnvironmentAssessment{CultureID: reading.CultureID, CapturedAt: reading.CapturedAt, Signals: signals, Stable: true, Safe: true, Score: 100}
	for _, signal := range signals {
		if !signal.WithinSafety {
			result.Safe = false
			result.Stable = false
			result.Score -= 30
			result.Attention = append(result.Attention, signal.Message)
			continue
		}
		if !signal.WithinTarget && !signal.WithinSafety {
			result.Stable = false
			result.Score -= 12
			result.Attention = append(result.Attention, signal.Message)
		}
	}
	if result.Score < 0 {
		result.Score = 0
	}
	sort.Strings(result.Attention)
	return result
}

func BuildEnvironmentWindow(readings []EnvironmentReading, policy EnvironmentPolicy) EnvironmentWindow {
	if len(readings) == 0 {
		return EnvironmentWindow{}
	}
	ordered := append([]EnvironmentReading(nil), readings...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].CapturedAt.Before(ordered[j].CapturedAt) })
	window := EnvironmentWindow{CultureID: ordered[0].CultureID, StartedAt: ordered[0].CapturedAt, EndedAt: ordered[len(ordered)-1].CapturedAt, Samples: len(ordered), Stable: true}
	for _, reading := range ordered {
		assessment := AssessEnvironment(reading, policy)
		if assessment.Stable {
			window.StableSamples++
		} else {
			window.Stable = false
		}
		if assessment.Safe {
			window.SafeSamples++
		}
		window.AverageTemperature += reading.Temperature
		window.AverageHumidity += reading.Humidity
		window.AverageCO2 += reading.CO2
		window.AverageAirflow += reading.Airflow
		if reading.Contamination > window.PeakContamination {
			window.PeakContamination = reading.Contamination
		}
	}
	total := float64(len(ordered))
	window.AverageTemperature = round2(window.AverageTemperature / total)
	window.AverageHumidity = round2(window.AverageHumidity / total)
	window.AverageCO2 = round2(window.AverageCO2 / total)
	window.AverageAirflow = round2(window.AverageAirflow / total)
	window.Stable = window.StableSamples >= policy.RequiredSamples && window.SafeSamples == window.Samples
	return window
}

func EnvironmentStable(readings []EnvironmentReading, policy EnvironmentPolicy) bool {
	window := BuildEnvironmentWindow(readings, policy)
	return window.Samples >= policy.RequiredSamples && window.Stable
}

func SelectRecentReadings(readings []EnvironmentReading, limit int) []EnvironmentReading {
	if limit <= 0 || len(readings) == 0 {
		return nil
	}
	result := append([]EnvironmentReading(nil), readings...)
	sort.Slice(result, func(i, j int) bool { return result[i].CapturedAt.After(result[j].CapturedAt) })
	if len(result) > limit {
		result = result[:limit]
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CapturedAt.Before(result[j].CapturedAt) })
	return result
}

func round2(value float64) float64 { return math.Round(value*100) / 100 }
