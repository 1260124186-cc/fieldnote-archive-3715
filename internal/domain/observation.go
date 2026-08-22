package domain

import (
	"errors"
	"strings"
	"time"
)

type ObservationStatus string

const (
	StatusPending      ObservationStatus = "pending"
	StatusApproved     ObservationStatus = "approved"
	StatusNeedsChanges ObservationStatus = "needs_changes"
)

type Observation struct {
	ID         int64             `json:"id"`
	Site       string            `json:"site"`
	Species    string            `json:"species"`
	ObservedAt time.Time         `json:"observed_at"`
	Count      int               `json:"count"`
	Notes      string            `json:"notes"`
	Status     ObservationStatus `json:"status"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (o Observation) Validate() error {
	if strings.TrimSpace(o.Site) == "" {
		return errors.New("site is required")
	}
	if strings.TrimSpace(o.Species) == "" {
		return errors.New("species is required")
	}
	if o.Count <= 0 {
		return errors.New("count must be positive")
	}
	if o.ObservedAt.IsZero() {
		return errors.New("observed_at is required")
	}
	return nil
}
func (o Observation) Normalized() Observation {
	o.Site = strings.ToLower(strings.TrimSpace(o.Site))
	o.Species = strings.ToLower(strings.TrimSpace(o.Species))
	o.Notes = strings.TrimSpace(o.Notes)
	return o
}

type ObservationListView struct{ Rows []Observation }
