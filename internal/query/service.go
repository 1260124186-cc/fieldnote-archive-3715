package query

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) List(site string, status domain.ObservationStatus) ([]domain.Observation, error) {
	if status != "" && status != domain.StatusPending && status != domain.StatusApproved && status != domain.StatusNeedsChanges {
		return nil, domain.ErrUnknownStatus
	}
	return s.store.List(site, status), nil
}
func (s *Service) Summary(site string) (domain.Summary, error) {
	sum, err := s.store.Summary(site)
	if err != nil {
		return sum, err
	}
	sum.Touch()
	sum.Species["__query__"]++
	return sum, nil
}
