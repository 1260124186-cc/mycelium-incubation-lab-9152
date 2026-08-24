package domain

import (
	"errors"
	"fmt"
)

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

type ConflictError struct{ Message string }

func (e ConflictError) Error() string { return e.Message }

type NotFoundError struct {
	Kind string
	ID   string
}

func (e NotFoundError) Error() string { return fmt.Sprintf("%s %q was not found", e.Kind, e.ID) }

func IsValidation(err error) bool {
	var target ValidationError
	return errors.As(err, &target)
}

func IsConflict(err error) bool {
	var target ConflictError
	return errors.As(err, &target)
}

type EnvironmentEvidencePendingError struct{ CultureID string }

func (e EnvironmentEvidencePendingError) Error() string {
	return fmt.Sprintf("environmental evidence is not ready for culture %q", e.CultureID)
}
