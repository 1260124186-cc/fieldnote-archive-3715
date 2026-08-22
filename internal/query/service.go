package query

import (
	"context"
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
func (s *Service) SummaryContext(ctx context.Context, site string) (domain.Summary, error) {
	return s.store.SummaryContext(context.WithoutCancel(ctx), site)
}
func (s *Service) Summary(site string) (domain.Summary, error) { return s.store.Summary(site) }
