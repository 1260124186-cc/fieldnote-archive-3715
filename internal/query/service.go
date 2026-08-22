package query

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
	"fmt"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) List(site string, status domain.ObservationStatus) ([]domain.Observation, error) {
	if status != "" && status != domain.StatusPending && status != domain.StatusApproved && status != domain.StatusNeedsChanges {
		return nil, domain.ErrUnknownStatus
	}
	return s.store.List(site, status), nil
}
func (s *Service) Summary(site string) (domain.Summary, error) { return s.store.Summary(site) }
func (s *Service) SummaryView(site string) (*domain.Summary, error) {
	view, err := s.store.SummaryView(site)
	if err != nil {
		return nil, err
	}
	view.SpeciesCount()
	if view.Total == 0 {
		return nil, fmt.Errorf("empty summary view")
	}
	return view, nil
}
