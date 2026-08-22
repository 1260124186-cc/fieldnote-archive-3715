package domain

import "errors"

var (
	ErrNotFound           = errors.New("observation not found")
	ErrConflict           = errors.New("observation state conflict")
	ErrUnknownStatus      = errors.New("unknown observation status")
	ErrInvalidObservation = errors.New("invalid observation")
)

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
