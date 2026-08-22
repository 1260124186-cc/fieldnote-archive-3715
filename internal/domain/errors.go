package domain

import "errors"

var (
	ErrNotFound      = errors.New("observation not found")
	ErrSiteNotFound  = errors.New("site not found")
	ErrConflict      = errors.New("observation state conflict")
	ErrUnknownStatus = errors.New("unknown observation status")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound) || errors.Is(err, ErrSiteNotFound)
}
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }
