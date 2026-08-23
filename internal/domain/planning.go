package domain

import (
	"sort"
	"strings"
	"time"
)

type ActionPriority string

const (
	PriorityObserve ActionPriority = "observe"
	PriorityAdjust  ActionPriority = "adjust"
	PriorityHold    ActionPriority = "hold"
)

type LabAction struct {
	ID          string         `json:"id"`
	Priority    ActionPriority `json:"priority"`
	Area        string         `json:"area"`
	Instruction string         `json:"instruction"`
	Reason      string         `json:"reason"`
	DueBy       time.Time      `json:"due_by"`
	Resolved    bool           `json:"resolved"`
}

type ActionPlan struct {
	CultureID       string      `json:"culture_id"`
	GeneratedAt     time.Time   `json:"generated_at"`
	ReadyForAdvance bool        `json:"ready_for_advance"`
	HoldRecommended bool        `json:"hold_recommended"`
	Actions         []LabAction `json:"actions"`
	Summary         string      `json:"summary"`
}

type IncubationForecast struct {
	CultureID           string  `json:"culture_id"`
	CurrentCoverage     int     `json:"current_coverage"`
	ProjectedCoverage   int     `json:"projected_coverage"`
	CoverageRate        float64 `json:"coverage_rate"`
	EstimatedReadyCycle int     `json:"estimated_ready_cycle"`
	Confidence          string  `json:"confidence"`
	Explanation         string  `json:"explanation"`
}

func BuildActionPlan(culture Culture, assessment EnvironmentAssessment, now time.Time) ActionPlan {
	plan := ActionPlan{CultureID: culture.ID, GeneratedAt: now.UTC(), ReadyForAdvance: culture.HasObservation(culture.CurrentCycle + 1), HoldRecommended: !assessment.Safe}
	for _, signal := range assessment.Signals {
		if signal.WithinTarget || (signal.WithinSafety && !signal.WithinTarget) {
			continue
		}
		action := actionForSignal(culture.ID, signal, now)
		plan.Actions = append(plan.Actions, action)
	}
	if culture.ChamberID == "" {
		plan.Actions = append(plan.Actions, LabAction{ID: culture.ID + "-assign", Priority: PriorityHold, Area: "assignment", Instruction: "assign a compatible chamber before recording another observation", Reason: "the culture has no active chamber", DueBy: now.UTC()})
	}
	if culture.CurrentCycle >= culture.Protocol.TargetCycles && !culture.EligibleForRelease() {
		plan.Actions = append(plan.Actions, LabAction{ID: culture.ID + "-review", Priority: PriorityObserve, Area: "release", Instruction: "review missing release evidence with the experiment lead", Reason: culture.ReleaseReason(), DueBy: now.UTC().Add(4 * time.Hour)})
	}
	sort.Slice(plan.Actions, func(i, j int) bool {
		if plan.Actions[i].Priority == plan.Actions[j].Priority {
			return plan.Actions[i].ID < plan.Actions[j].ID
		}
		return actionRank(plan.Actions[i].Priority) < actionRank(plan.Actions[j].Priority)
	})
	plan.Summary = planSummary(culture, assessment, plan.Actions)
	return plan
}

func actionForSignal(cultureID string, signal SignalAssessment, now time.Time) LabAction {
	priority := PriorityAdjust
	due := now.UTC().Add(6 * time.Hour)
	instruction := "recheck the chamber setting and document the adjustment"
	if !signal.WithinSafety {
		priority = PriorityHold
		due = now.UTC()
		instruction = "pause the next cycle and correct the chamber condition before proceeding"
	}
	area := string(signal.Signal)
	if signal.Signal == SignalContamination {
		instruction = "inspect sterile handling and isolate the culture until contamination is within limit"
	}
	return LabAction{ID: cultureID + "-" + area, Priority: priority, Area: area, Instruction: instruction, Reason: signal.Message, DueBy: due}
}

func actionRank(priority ActionPriority) int {
	switch priority {
	case PriorityHold:
		return 0
	case PriorityAdjust:
		return 1
	default:
		return 2
	}
}

func planSummary(culture Culture, assessment EnvironmentAssessment, actions []LabAction) string {
	if len(actions) == 0 && assessment.Stable {
		return "environment is stable; continue the planned incubation cycle"
	}
	if !assessment.Safe {
		return "hold recommended until unsafe environmental signals are corrected"
	}
	if culture.State == CultureHeld {
		return "culture requires review before a release decision"
	}
	return "record the listed adjustments before the next scheduled advance"
}

func ForecastCulture(culture Culture) IncubationForecast {
	forecast := IncubationForecast{CultureID: culture.ID, EstimatedReadyCycle: culture.Protocol.TargetCycles, Confidence: "low", Explanation: "more observations are needed to estimate coverage progress"}
	latest, ok := culture.LatestObservation()
	if !ok {
		return forecast
	}
	forecast.CurrentCoverage = latest.Coverage
	forecast.ProjectedCoverage = latest.Coverage
	if len(culture.Observations) == 1 {
		forecast.Confidence = "limited"
		forecast.Explanation = "one observation establishes only a starting point"
		return forecast
	}
	first := culture.Observations[0]
	steps := len(culture.Observations) - 1
	if steps < 1 {
		steps = 1
	}
	forecast.CoverageRate = float64(latest.Coverage-first.Coverage) / float64(steps)
	remaining := culture.Protocol.MinimumCoverage - latest.Coverage
	if forecast.CoverageRate > 0 && remaining > 0 {
		extra := int(float64(remaining) / forecast.CoverageRate)
		if float64(extra)*forecast.CoverageRate < float64(remaining) {
			extra++
		}
		forecast.EstimatedReadyCycle = culture.CurrentCycle + extra
		forecast.ProjectedCoverage = latest.Coverage + int(forecast.CoverageRate*float64(extra))
	}
	if latest.Coverage >= culture.Protocol.MinimumCoverage {
		forecast.EstimatedReadyCycle = culture.CurrentCycle
		forecast.ProjectedCoverage = latest.Coverage
	}
	if len(culture.Observations) >= 3 {
		forecast.Confidence = "moderate"
		forecast.Explanation = "projection uses multiple recorded coverage observations"
	} else {
		forecast.Confidence = "limited"
		forecast.Explanation = "projection uses a short observation history"
	}
	return forecast
}

func GroupActions(actions []LabAction) map[ActionPriority][]LabAction {
	result := map[ActionPriority][]LabAction{PriorityHold: {}, PriorityAdjust: {}, PriorityObserve: {}}
	for _, action := range actions {
		result[action.Priority] = append(result[action.Priority], action)
	}
	return result
}

func ActionKeywords(plan ActionPlan) []string {
	seen := map[string]bool{}
	for _, action := range plan.Actions {
		for _, token := range strings.Fields(strings.ToLower(action.Area + " " + action.Reason)) {
			if len(token) > 3 {
				seen[token] = true
			}
		}
	}
	result := make([]string, 0, len(seen))
	for token := range seen {
		result = append(result, token)
	}
	sort.Strings(result)
	return result
}
