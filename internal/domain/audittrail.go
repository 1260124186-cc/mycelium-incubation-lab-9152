package domain

import "sort"

type EventSummary struct {
	Total     int         `json:"total"`
	Lifecycle int         `json:"lifecycle"`
	Latest    EventType   `json:"latest"`
	Types     []EventType `json:"types"`
}

func SummarizeEvents(events []Event) EventSummary {
	summary := EventSummary{Total: len(events)}
	seen := map[EventType]bool{}
	for _, event := range events {
		if event.IsLifecycleEvent() {
			summary.Lifecycle++
		}
		summary.Latest = event.Type
		if !seen[event.Type] {
			seen[event.Type] = true
			summary.Types = append(summary.Types, event.Type)
		}
	}
	sort.Slice(summary.Types, func(i, j int) bool { return summary.Types[i] < summary.Types[j] })
	return summary
}

func LatestEvent(events []Event) (Event, bool) {
	if len(events) == 0 {
		return Event{}, false
	}
	latest := events[0]
	for _, event := range events[1:] {
		if event.At.After(latest.At) {
			latest = event
		}
	}
	return latest, true
}

func EventsForType(events []Event, kind EventType) []Event {
	matched := make([]Event, 0)
	for _, event := range events {
		if event.Type == kind {
			matched = append(matched, event)
		}
	}
	return matched
}
