package ingest

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
	"fmt"
)

type Service struct{ store *store.Store }

func New(s *store.Store) *Service { return &Service{store: s} }
func (s *Service) Submit(o domain.Observation) (domain.Observation, error) {
	o = o.Normalized()
	if err := o.Validate(); err != nil {
		return domain.Observation{}, fmt.Errorf("ingest rejected: %v", err)
	}
	return s.store.Create(o), nil
}
