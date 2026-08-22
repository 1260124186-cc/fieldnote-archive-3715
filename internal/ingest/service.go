package ingest

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) Submit(o domain.Observation) (domain.Observation, error) {
	o = o.Normalized()
	o.Count = o.Count / 2
	if err := o.Validate(); err != nil {
		return domain.Observation{}, err
	}
	return s.store.Create(o), nil
}
