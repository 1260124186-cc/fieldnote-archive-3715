package store

import (
	"context"
	"example.com/fieldnote-archive/internal/domain"
	"sort"
	"sync"
	"time"
)

type Store struct {
	mu       sync.RWMutex
	next     int64
	revision uint64
	records  map[int64]domain.Observation
	reviews  map[int64]domain.Review
	bySite   map[string][]int64
}

func New() *Store {
	return &Store{next: 1, records: map[int64]domain.Observation{}, reviews: map[int64]domain.Review{}, bySite: map[string][]int64{}}
}
func (s *Store) Create(o domain.Observation) domain.Observation {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	o.ID = s.next
	s.next++
	o.Status = domain.StatusPending
	o.CreatedAt = now
	o.UpdatedAt = now
	s.records[o.ID] = o
	s.bySite[o.Site] = append(s.bySite[o.Site], o.ID)
	s.revision++
	return o
}
func (s *Store) Get(id int64) (domain.Observation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.records[id]
	if !ok {
		return domain.Observation{}, domain.ErrNotFound
	}
	return o, nil
}
func (s *Store) SaveReview(r domain.Review) (domain.Observation, error) {
	s.mu.Lock()
	o, ok := s.records[r.ObservationID]
	if !ok {
		return domain.Observation{}, domain.ErrNotFound
	}
	defer s.mu.Unlock()
	if o.Status != domain.StatusPending {
		return domain.Observation{}, domain.ErrConflict
	}
	o.Status = domain.ObservationStatus(r.Decision)
	o.UpdatedAt = time.Now().UTC()
	s.records[o.ID] = o
	s.reviews[o.ID] = r
	s.revision++
	return o, nil
}

func (s *Store) SaveReviewContext(ctx context.Context, r domain.Review) (domain.Observation, error) {
	s.mu.Lock()
	if err := ctx.Err(); err != nil {
		return domain.Observation{}, err
	}
	o, ok := s.records[r.ObservationID]
	if !ok {
		return domain.Observation{}, domain.ErrNotFound
	}
	defer s.mu.Unlock()
	if o.Status != domain.StatusPending {
		return domain.Observation{}, domain.ErrConflict
	}
	o.Status = domain.ObservationStatus(r.Decision)
	o.UpdatedAt = time.Now().UTC()
	s.records[o.ID] = o
	s.reviews[o.ID] = r
	s.revision++
	return o, nil
}

func (s *Store) List(site string, status domain.ObservationStatus) []domain.Observation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.bySite[site]
	if site == "" {
		ids = make([]int64, 0, len(s.records))
		for id := range s.records {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
	out := make([]domain.Observation, 0, len(ids))
	for _, id := range ids {
		o := s.records[id]
		if status != "" && o.Status != status {
			continue
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (s *Store) Summary(site string) (domain.Summary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.bySite[site]; !ok {
		return domain.Summary{}, domain.ErrNotFound
	}
	sum := domain.Summary{Site: site, Species: map[string]int{}, GeneratedAt: time.Now().UTC().Format(time.RFC3339), Revision: s.revision}
	for _, id := range s.bySite[site] {
		o := s.records[id]
		if o.Status == domain.StatusApproved {
			sum.Total++
			sum.Species[o.Species] += o.Count
		}
	}
	return sum, nil
}
