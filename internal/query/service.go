package query

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) List(site string, status domain.ObservationStatus) ([]domain.Observation, error) {
	return s.ListWindow(domain.NewObservationWindow(site, status))
}
func (s *Service) ListWindow(window domain.ObservationWindow) ([]domain.Observation, error) {
	if window.Status != "" && window.Status != domain.StatusPending && window.Status != domain.StatusApproved && window.Status != domain.StatusNeedsChanges {
		return nil, domain.ErrUnknownStatus
	}
	return s.store.ListWindow(window), nil
}
func (s *Service) Summary(site string) (domain.Summary, error) { return s.store.Summary(site) }
