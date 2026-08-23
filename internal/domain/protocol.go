package domain

import "fmt"

type Protocol struct {
	Name               string  `json:"name"`
	TargetCycles       int     `json:"target_cycles"`
	MinimumCoverage    int     `json:"minimum_coverage"`
	StableObservations int     `json:"stable_observations"`
	MinimumTemperature float64 `json:"minimum_temperature"`
	MaximumTemperature float64 `json:"maximum_temperature"`
	MinimumHumidity    float64 `json:"minimum_humidity"`
	MaximumHumidity    float64 `json:"maximum_humidity"`
}

func (p Protocol) Validate() error {
	if p.Name == "" {
		return ValidationError{Field: "protocol", Message: "name is required"}
	}
	if p.TargetCycles < 1 {
		return ValidationError{Field: "protocol", Message: "target cycles must be positive"}
	}
	if p.MinimumCoverage < 0 || p.MinimumCoverage > 100 {
		return ValidationError{Field: "protocol", Message: "minimum coverage must be between zero and one hundred"}
	}
	if p.StableObservations < 1 {
		return ValidationError{Field: "protocol", Message: "stable observations must be positive"}
	}
	if p.MinimumTemperature > p.MaximumTemperature {
		return ValidationError{Field: "protocol", Message: "temperature range is inverted"}
	}
	if p.MinimumHumidity > p.MaximumHumidity {
		return ValidationError{Field: "protocol", Message: "humidity range is inverted"}
	}
	return nil
}

func StandardProtocol() Protocol {
	return Protocol{Name: "standard", TargetCycles: 3, MinimumCoverage: 70, StableObservations: 2, MinimumTemperature: 20, MaximumTemperature: 25, MinimumHumidity: 70, MaximumHumidity: 88}
}
func FastProtocol() Protocol {
	return Protocol{Name: "fast", TargetCycles: 2, MinimumCoverage: 62, StableObservations: 1, MinimumTemperature: 21, MaximumTemperature: 26, MinimumHumidity: 68, MaximumHumidity: 90}
}

func ProtocolByName(name string) (Protocol, error) {
	var protocol Protocol
	switch name {
	case "standard":
		protocol = StandardProtocol()
	case "fast":
		protocol = FastProtocol()
	default:
		return Protocol{}, ValidationError{Field: "protocol", Message: fmt.Sprintf("unknown protocol %q", name)}
	}
	return protocol, nil
}
