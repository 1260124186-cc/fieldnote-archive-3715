package domain

import (
	"errors"
	"strings"
	"time"
)

type ReviewDecision string

const (
	DecisionApproved     ReviewDecision = "approved"
	DecisionNeedsChanges ReviewDecision = "needs_changes"
)

type Review struct {
	ObservationID int64          `json:"observation_id"`
	Reviewer      string         `json:"reviewer"`
	Decision      ReviewDecision `json:"decision"`
	Comment       string         `json:"comment"`
	ReviewedAt    time.Time      `json:"reviewed_at"`
}

func (r Review) Validate() error {
	if strings.TrimSpace(r.Reviewer) == "" {
		return errors.New("reviewer is required")
	}
	if r.Decision != DecisionApproved && r.Decision != DecisionNeedsChanges {
		return errors.New("unsupported decision")
	}
	if strings.TrimSpace(r.Comment) == "" {
		return errors.New("comment is required")
	}
	return nil
}
func (r Review) IsTerminal() bool {
	return r.Decision == DecisionApproved || r.Decision == DecisionNeedsChanges
}

func (r Review) Normalized() Review {
	r.Reviewer = strings.TrimSpace(r.Reviewer)
	r.Comment = strings.TrimSpace(r.Comment)
	return r
}
