package store

import (
	"example.com/fieldnote-archive/internal/domain"
	"testing"
	"time"
)

func TestStoreWorkflow(t *testing.T) {
	s := New()
	o := s.Create(domain.Observation{Site: "ridge", Species: "sparrow", ObservedAt: time.Now(), Count: 2})
	if o.ID != 1 {
		t.Fatal(o.ID)
	}
	got, err := s.SaveReview(domain.Review{ObservationID: o.ID, Reviewer: "r", Decision: domain.DecisionApproved, Comment: "ok"})
	if err != nil || got.Status != domain.StatusApproved {
		t.Fatal(got, err)
	}
	sum, err := s.Summary("ridge")
	if err != nil || sum.Total != 1 || sum.Species["sparrow"] != 2 {
		t.Fatal(sum, err)
	}
}
