package domain

import "strings"

type Moisture string

const (
	MoistureDry      Moisture = "dry"
	MoistureBalanced Moisture = "balanced"
	MoistureWet      Moisture = "wet"
)

type Observation struct {
	CultureID string   `json:"culture_id"`
	Cycle     int      `json:"cycle"`
	Coverage  int      `json:"coverage"`
	Moisture  Moisture `json:"moisture"`
	Note      string   `json:"note"`
}

func (o Observation) Validate() error {
	if o.CultureID == "" {
		return ValidationError{Field: "culture_id", Message: "is required"}
	}
	if o.Cycle < 1 {
		return ValidationError{Field: "cycle", Message: "must be positive"}
	}
	if o.Coverage < 0 || o.Coverage > 100 {
		return ValidationError{Field: "coverage", Message: "must be between zero and one hundred"}
	}
	if !IsKnownMoisture(o.Moisture) {
		return ValidationError{Field: "moisture", Message: "must be dry, balanced, or wet"}
	}
	if len(strings.TrimSpace(o.Note)) > 500 {
		return ValidationError{Field: "note", Message: "is too long"}
	}
	return nil
}
func (o Observation) IsStable(minimumCoverage int) bool {
	return o.Coverage >= minimumCoverage && o.Moisture == MoistureBalanced
}
func (o Observation) Summary() string {
	return string(o.Moisture) + " at " + itoa(o.Coverage) + " percent coverage"
}
func itoa(v int) string {
	const digits = "0123456789"
	if v == 0 {
		return "0"
	}
	result := ""
	for v > 0 {
		result = string(digits[v%10]) + result
		v /= 10
	}
	return result
}
