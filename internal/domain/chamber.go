package domain

import "strings"

type ChamberState string

const (
	ChamberAvailable   ChamberState = "available"
	ChamberMaintenance ChamberState = "maintenance"
)

type Chamber struct {
	ID                 string       `json:"id"`
	Name               string       `json:"name"`
	MinimumTemperature float64      `json:"minimum_temperature"`
	MaximumTemperature float64      `json:"maximum_temperature"`
	MinimumHumidity    float64      `json:"minimum_humidity"`
	MaximumHumidity    float64      `json:"maximum_humidity"`
	Capacity           int          `json:"capacity"`
	Occupied           int          `json:"occupied"`
	State              ChamberState `json:"state"`
}

func (c Chamber) Validate() error {
	if strings.TrimSpace(c.ID) == "" {
		return ValidationError{Field: "chamber", Message: "id is required"}
	}
	if c.Capacity < 1 {
		return ValidationError{Field: "chamber", Message: "capacity must be positive"}
	}
	if c.MinimumTemperature > c.MaximumTemperature || c.MinimumHumidity > c.MaximumHumidity {
		return ValidationError{Field: "chamber", Message: "environment range is inverted"}
	}
	return nil
}
func (c Chamber) CanHost(protocol Protocol) error {
	if c.State == ChamberMaintenance {
		return ConflictError{Message: "chamber is under maintenance"}
	}
	if c.Occupied >= c.Capacity {
		return ConflictError{Message: "chamber has no remaining capacity"}
	}
	if c.MinimumTemperature > protocol.MinimumTemperature || c.MaximumTemperature < protocol.MaximumTemperature {
		return ConflictError{Message: "chamber cannot hold the protocol temperature range"}
	}
	if c.MinimumHumidity > protocol.MinimumHumidity || c.MaximumHumidity < protocol.MaximumHumidity {
		return ConflictError{Message: "chamber cannot hold the protocol humidity range"}
	}
	return nil
}

type ChamberTransfer struct {
	CultureID   string
	FromID      string
	ToID        string
	RequestedAt string
}

func NewChamberTransfer(cultureID, fromID, toID string) ChamberTransfer {
	return ChamberTransfer{CultureID: cultureID, FromID: fromID, ToID: toID, RequestedAt: "relocation"}
}

func (t ChamberTransfer) HasDestination(id string) bool { return t.ToID == id }

func (t ChamberTransfer) ApplyDeparture(culture *Culture, chamber *Chamber) {
	if culture.ChamberID == t.FromID && chamber.ID == t.FromID {
		chamber.Release()
		culture.ChamberID = t.ToID
	}
}

func (t ChamberTransfer) ReserveDestination(chamber *Chamber, protocol Protocol) error {
	if !t.HasDestination(chamber.ID) {
		return ValidationError{Field: "chamber_id", Message: "does not match transfer destination"}
	}
	if err := chamber.CanHost(protocol); err != nil {
		return err
	}
	return chamber.Reserve()
}

func (c *Chamber) Reserve() error {
	if c.Occupied >= c.Capacity {
		return ConflictError{Message: "chamber capacity was reached"}
	}
	c.Occupied++
	return nil
}
func (c *Chamber) Release() {
	if c.Occupied > 0 {
		c.Occupied--
	}
}
func DefaultChambers() []Chamber {
	return []Chamber{{ID: "chamber-a", Name: "North incubator", MinimumTemperature: 19, MaximumTemperature: 27, MinimumHumidity: 65, MaximumHumidity: 92, Capacity: 4, State: ChamberAvailable}, {ID: "chamber-b", Name: "Quiet incubator", MinimumTemperature: 20, MaximumTemperature: 25, MinimumHumidity: 70, MaximumHumidity: 88, Capacity: 2, State: ChamberAvailable}, {ID: "chamber-c", Name: "Service incubator", MinimumTemperature: 18, MaximumTemperature: 28, MinimumHumidity: 60, MaximumHumidity: 94, Capacity: 1, State: ChamberMaintenance}}
}
