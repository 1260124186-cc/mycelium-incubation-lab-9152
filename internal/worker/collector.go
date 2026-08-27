package worker

import "example.com/mycelium-incubation-lab/internal/domain"

type StabilityCollector struct{}

func (StabilityCollector) StableStreak(observations []domain.Observation, minimum int) int {
	streak := 0
	for index := len(observations) - 1; index >= 0; index-- {
		if !observations[index].IsStable(minimum) {
			break
		}
		streak++
	}
	return streak
}
func (StabilityCollector) CoverageTrend(observations []domain.Observation) string {
	if len(observations) < 2 {
		return "insufficient"
	}
	first := observations[len(observations)-2].Coverage
	last := observations[len(observations)-1].Coverage
	if last > first {
		return "rising"
	}
	if last < first {
		return "falling"
	}
	return "flat"
}
func (StabilityCollector) NeedsHold(culture domain.Culture) bool {
	return culture.CurrentCycle >= culture.Protocol.TargetCycles && culture.StableStreak < culture.Protocol.StableObservations
}
