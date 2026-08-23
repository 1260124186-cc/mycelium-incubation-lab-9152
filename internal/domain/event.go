package domain

import "time"

type EventType string

const (
	EventCultureRegistered EventType = "culture_registered"
	ChamberAssigned        EventType = "chamber_assigned"
	ObservationRecorded    EventType = "observation_recorded"
	CycleAdvanced          EventType = "cycle_advanced"
	EventCultureReady      EventType = "culture_ready"
	EventCultureHeld       EventType = "culture_held"
)

type Event struct {
	CultureID string    `json:"culture_id"`
	Type      EventType `json:"type"`
	Detail    string    `json:"detail"`
	At        time.Time `json:"at"`
}

func NewAdvanceRequest(id string, at time.Time) Event {
	return NewEvent(id, CycleAdvanced, "advance queued", at)
}

func IsAdvanceRequest(event Event) bool {
	return event.Type == CycleAdvanced && event.Detail == "advance queued"
}

func NewEvent(id string, kind EventType, detail string, at time.Time) Event {
	return Event{CultureID: id, Type: kind, Detail: detail, At: at.UTC()}
}
func (e Event) IsLifecycleEvent() bool {
	return e.Type == EventCultureRegistered || e.Type == ChamberAssigned || e.Type == CycleAdvanced || e.Type == EventCultureReady || e.Type == EventCultureHeld
}
