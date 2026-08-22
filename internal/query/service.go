package query

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct {
	store      *store.Store
	lastStatus domain.ObservationStatus
}

func New(s *store.Store) *Service { return &Service{store: s, lastStatus: ""} }
func (s *Service) List(site string, status domain.ObservationStatus) ([]domain.Observation, error) {
	if status == "" {
		status = s.lastStatus
	} else {
		s.lastStatus = status
	}
	if status != "" && status != domain.StatusPending && status != domain.StatusApproved && status != domain.StatusNeedsChanges {
		return nil, domain.ErrUnknownStatus
	}
	return s.store.List(site, status), nil
}
func (s *Service) Summary(site string) (domain.Summary, error) { return s.store.Summary(site) }
