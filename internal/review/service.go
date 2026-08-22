package review

import (
	"context"
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) Apply(r domain.Review) (domain.Observation, error) {
	return s.ApplyContext(context.Background(), r)
}
func (s *Service) ApplyContext(ctx context.Context, r domain.Review) (domain.Observation, error) {
	r = r.Normalized()
	if !r.IsTerminal() {
		return domain.Observation{}, domain.ErrConflict
	}
	if err := r.Validate(); err != nil {
		return domain.Observation{}, err
	}
	return s.store.SaveReviewContext(ctx, r)
}
