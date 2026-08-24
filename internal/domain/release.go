package domain

import "time"

type ReleaseSummary struct {
	CultureID          string    `json:"culture_id"`
	Species            string    `json:"species"`
	ChamberID          string    `json:"chamber_id"`
	Eligible           bool      `json:"eligible"`
	Reason             string    `json:"reason"`
	CompletedCycles    int       `json:"completed_cycles"`
	StableObservations int       `json:"stable_observations"`
	GeneratedAt        time.Time `json:"generated_at"`
}

func BuildReleaseSummary(culture Culture, now time.Time) ReleaseSummary {
	return ReleaseSummary{CultureID: culture.ID, Species: culture.Species, ChamberID: culture.ChamberID, Eligible: culture.State == CultureReady, Reason: culture.ReleaseReason(), CompletedCycles: culture.CurrentCycle, StableObservations: culture.StableStreak, GeneratedAt: now.UTC()}
}

func HoldReleaseSummary(summary ReleaseSummary, reason string) ReleaseSummary {
	summary.Eligible = false
	summary.Reason = reason
	return summary
}
