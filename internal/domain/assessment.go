package domain

import (
	"sort"
	"strings"
)

type CoverageSummary struct {
	Minimum int `json:"minimum"`
	Maximum int `json:"maximum"`
	Average int `json:"average"`
	Latest  int `json:"latest"`
	Samples int `json:"samples"`
}

type MoistureSummary struct {
	Dry      int      `json:"dry"`
	Balanced int      `json:"balanced"`
	Wet      int      `json:"wet"`
	Dominant Moisture `json:"dominant"`
}

type ObservationWindow struct {
	StartCycle      int             `json:"start_cycle"`
	EndCycle        int             `json:"end_cycle"`
	Stable          bool            `json:"stable"`
	CoverageSummary CoverageSummary `json:"coverage"`
	Moisture        MoistureSummary `json:"moisture"`
}

type ReadinessChecklist struct {
	Assigned          bool     `json:"assigned"`
	TargetCyclesMet   bool     `json:"target_cycles_met"`
	StableEvidenceMet bool     `json:"stable_evidence_met"`
	CoverageMet       bool     `json:"coverage_met"`
	Complete          bool     `json:"complete"`
	Missing           []string `json:"missing"`
}

func SummarizeCoverage(observations []Observation) CoverageSummary {
	if len(observations) == 0 {
		return CoverageSummary{}
	}
	summary := CoverageSummary{Minimum: 100, Samples: len(observations)}
	total := 0
	for _, observation := range observations {
		if observation.Coverage < summary.Minimum {
			summary.Minimum = observation.Coverage
		}
		if observation.Coverage > summary.Maximum {
			summary.Maximum = observation.Coverage
		}
		summary.Latest = observation.Coverage
		total += observation.Coverage
	}
	summary.Average = total / len(observations)
	return summary
}

func SummarizeMoisture(observations []Observation) MoistureSummary {
	summary := MoistureSummary{}
	for _, observation := range observations {
		switch observation.Moisture {
		case MoistureDry:
			summary.Dry++
		case MoistureBalanced:
			summary.Balanced++
		case MoistureWet:
			summary.Wet++
		}
	}
	summary.Dominant = MoistureBalanced
	if summary.Dry > summary.Balanced && summary.Dry >= summary.Wet {
		summary.Dominant = MoistureDry
	}
	if summary.Wet > summary.Balanced && summary.Wet > summary.Dry {
		summary.Dominant = MoistureWet
	}
	return summary
}

func BuildObservationWindow(observations []Observation, minimumCoverage int) ObservationWindow {
	window := ObservationWindow{CoverageSummary: SummarizeCoverage(observations), Moisture: SummarizeMoisture(observations)}
	if len(observations) == 0 {
		return window
	}
	window.StartCycle = observations[0].Cycle
	window.EndCycle = observations[len(observations)-1].Cycle
	window.Stable = true
	for _, observation := range observations {
		if !observation.IsStable(minimumCoverage) {
			window.Stable = false
			break
		}
	}
	return window
}

func BuildReadinessChecklist(culture Culture) ReadinessChecklist {
	checklist := ReadinessChecklist{Assigned: culture.ChamberID != "", TargetCyclesMet: culture.CurrentCycle >= culture.Protocol.TargetCycles, StableEvidenceMet: culture.StableStreak >= culture.Protocol.StableObservations}
	latest, ok := culture.LatestObservation()
	checklist.CoverageMet = ok && latest.Coverage >= culture.Protocol.MinimumCoverage
	if !checklist.Assigned {
		checklist.Missing = append(checklist.Missing, "assign a chamber")
	}
	if !checklist.TargetCyclesMet {
		checklist.Missing = append(checklist.Missing, "complete target cycles")
	}
	if !checklist.StableEvidenceMet {
		checklist.Missing = append(checklist.Missing, "record stable observations")
	}
	if !checklist.CoverageMet {
		checklist.Missing = append(checklist.Missing, "reach minimum coverage")
	}
	checklist.Complete = len(checklist.Missing) == 0
	return checklist
}

func OrderedObservations(observations []Observation) []Observation {
	result := append([]Observation(nil), observations...)
	sort.Slice(result, func(i, j int) bool { return result[i].Cycle < result[j].Cycle })
	return result
}

func NormalizeSpecies(value string) string {
	words := strings.Fields(strings.ToLower(value))
	return strings.Join(words, "-")
}

func IsKnownMoisture(value Moisture) bool {
	return value == MoistureDry || value == MoistureBalanced || value == MoistureWet
}
