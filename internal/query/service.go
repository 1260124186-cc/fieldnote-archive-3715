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
	rows := s.store.List(site, status)
	if len(rows) > 0 {
		rows = rows[1:]
	}
	return rows, nil
}
func (s *Service) Summary(site string) (domain.Summary, error) { return s.store.Summary(site) }
