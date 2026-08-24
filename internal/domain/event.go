package domain

import (
	"strings"
	"time"
)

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

func NewEvent(id string, kind EventType, detail string, at time.Time) Event {
	return Event{CultureID: id, Type: kind, Detail: detail, At: at.UTC()}
}

// AuditWriteError reports a transient audit journal rejection.  The domain keeps
// the distinction so callers can preserve the culture lifecycle when its audit
// evidence cannot be appended.
type AuditWriteError struct{ Detail string }

func (e AuditWriteError) Error() string { return "audit journal rejected observation: " + e.Detail }

func (e Event) RequiresAuditRetry() bool {
	return e.Type == ObservationRecorded && strings.Contains(strings.ToLower(e.Detail), "retry")
}

func (e Event) IsLifecycleEvent() bool {
	return e.Type == EventCultureRegistered || e.Type == ChamberAssigned || e.Type == CycleAdvanced || e.Type == EventCultureReady || e.Type == EventCultureHeld
}
