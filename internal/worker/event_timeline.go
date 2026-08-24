package worker

import (
	"example.com/mycelium-incubation-lab/internal/domain"
	"sort"
)

type EventTimeline struct {
	Entries []domain.Event `json:"entries"`
	Newest  domain.Event   `json:"newest"`
}

func BuildEventTimeline(events []domain.Event) EventTimeline {
	sort.Slice(events, func(i, j int) bool {
		return events[i].At.After(events[j].At)
	})
	timeline := EventTimeline{Entries: events}
	if len(events) > 0 {
		timeline.Newest = events[0]
	}
	return timeline
}
