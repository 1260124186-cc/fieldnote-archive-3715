package domain

import "errors"

type ConflictError struct{ Cause error }

func (e ConflictError) Error() string { return "observation state conflict" }

var (
	ErrNotFound      = errors.New("observation not found")
	ErrConflict      = ConflictError{Cause: errors.New("observation state conflict")}
	ErrUnknownStatus = errors.New("unknown observation status")
)

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
