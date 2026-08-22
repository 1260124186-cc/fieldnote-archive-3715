package ingest_test

import (
	"errors"
	"testing"

	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/store"
)

func TestIngestPreservesInvalidObservationIdentity(t *testing.T) {
	_, err := ingest.New(store.New()).Submit(domain.Observation{Species: "owl", Count: 1})
	if !errors.Is(err, domain.ErrInvalidObservation) {
		t.Fatalf("expected invalid observation identity, got %v", err)
	}
}
