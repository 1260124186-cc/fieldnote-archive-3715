package review

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) Apply(r domain.Review) (domain.Observation, error) {
	r = r.Normalized()
	if err := r.Validate(); err != nil {
		return domain.Observation{}, err
	}
	return s.store.SaveReview(r)
}
