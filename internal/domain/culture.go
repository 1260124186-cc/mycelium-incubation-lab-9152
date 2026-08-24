package domain

import (
	"fmt"
	"strings"
	"time"
)

type CultureState string

const (
	CultureRegistered CultureState = "registered"
	CultureAssigned   CultureState = "assigned"
	CultureIncubating CultureState = "incubating"
	CultureReady      CultureState = "ready"
	CultureHeld       CultureState = "held"
)

type Culture struct {
	ID           string        `json:"id"`
	Species      string        `json:"species"`
	Protocol     Protocol      `json:"protocol"`
	State        CultureState  `json:"state"`
	ChamberID    string        `json:"chamber_id,omitempty"`
	CurrentCycle int           `json:"current_cycle"`
	Observations []Observation `json:"observations"`
	StableStreak int           `json:"stable_streak"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

func NewCulture(id, species string, protocol Protocol, now time.Time) (Culture, error) {
	if strings.TrimSpace(id) == "" {
		return Culture{}, ValidationError{Field: "id", Message: "is required"}
	}
	if strings.TrimSpace(species) == "" {
		return Culture{}, ValidationError{Field: "species", Message: "is required"}
	}
	if err := protocol.Validate(); err != nil {
		return Culture{}, err
	}
	return Culture{ID: id, Species: NormalizeSpecies(species), Protocol: protocol, State: CultureRegistered, CreatedAt: now.UTC(), UpdatedAt: now.UTC()}, nil
}
func (c *Culture) Assign(chamberID string, now time.Time) error {
	if c.State != CultureRegistered {
		return ConflictError{Message: "culture is not waiting for a chamber"}
	}
	if strings.TrimSpace(chamberID) == "" {
		return ValidationError{Field: "chamber_id", Message: "is required"}
	}
	c.ChamberID = chamberID
	c.State = CultureAssigned
	c.UpdatedAt = now.UTC()
	return nil
}
func (c *Culture) Record(observation Observation, now time.Time) error {
	if c.State != CultureAssigned && c.State != CultureIncubating {
		return ConflictError{Message: "culture is not accepting observations"}
	}
	if observation.CultureID != c.ID {
		return ValidationError{Field: "culture_id", Message: "does not match culture"}
	}
	if observation.Cycle != c.CurrentCycle+1 {
		return ConflictError{Message: fmt.Sprintf("observation must be for cycle %d", c.CurrentCycle+1)}
	}
	if err := observation.Validate(); err != nil {
		return err
	}
	for _, existing := range c.Observations {
		if existing.Cycle == observation.Cycle {
			return ConflictError{Message: "an observation already exists for this cycle"}
		}
	}
	c.Observations = append(c.Observations, observation)
	if observation.IsStable(c.Protocol.MinimumCoverage) {
		c.StableStreak++
	} else {
		c.StableStreak = 0
	}
	c.State = CultureIncubating
	c.UpdatedAt = now.UTC()
	return nil
}
func (c *Culture) Advance(now time.Time) error {
	if c.State != CultureAssigned && c.State != CultureIncubating {
		return ConflictError{Message: "culture cannot advance from current state"}
	}
	next := c.CurrentCycle + 1
	if !c.HasObservation(next) {
		return ConflictError{Message: fmt.Sprintf("cycle %d needs an observation before advance", next)}
	}
	c.CurrentCycle = next
	c.UpdatedAt = now.UTC()
	if c.EligibleForRelease() {
		c.State = CultureReady
	} else if c.CurrentCycle >= c.Protocol.TargetCycles {
		c.State = CultureHeld
	}
	return nil
}
func (c Culture) HasObservation(cycle int) bool {
	for _, observation := range c.Observations {
		if observation.Cycle == cycle {
			return true
		}
	}
	return false
}
func (c Culture) EligibleForRelease() bool {
	return c.CurrentCycle >= c.Protocol.TargetCycles && c.StableStreak >= c.Protocol.StableObservations && c.State != CultureHeld
}
func (c Culture) LatestObservation() (Observation, bool) {
	if len(c.Observations) == 0 {
		return Observation{}, false
	}
	return c.Observations[len(c.Observations)-1], true
}
func (c Culture) ReleaseReason() string {
	if c.State == CultureReady {
		return "eligible"
	}
	if c.CurrentCycle < c.Protocol.TargetCycles {
		return "target cycles are incomplete"
	}
	if c.StableStreak < c.Protocol.StableObservations {
		return "stable observations are incomplete"
	}
	return "culture is held"
}
