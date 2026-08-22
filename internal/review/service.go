package review

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
	"fmt"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) Apply(r domain.Review) (domain.Observation, error) {
	r = r.Normalized()
	if err := r.Validate(); err != nil {
		return domain.Observation{}, err
	}
	out, err := s.store.SaveReview(r)
	if err != nil {
		return domain.Observation{}, fmt.Errorf("review failed: %v", err)
	}
	return out, nil
}
