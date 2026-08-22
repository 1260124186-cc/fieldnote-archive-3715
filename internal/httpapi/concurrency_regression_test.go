package httpapi_test

import (
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
	"testing"
	"time"
)

func TestStoreSequentialCreateRemainsValid(t *testing.T) {
	s := store.New()
	for i := 0; i < 3; i++ {
		s.Create(domain.Observation{Site: "ridge", Species: "owl", ObservedAt: time.Now(), Count: 1})
	}
	rows := s.List("ridge", domain.StatusPending)
	if len(rows) != 3 {
		t.Fatal(len(rows))
	}
	if rows[0].ID != 1 || rows[2].ID != 3 {
		t.Fatal(rows)
	}
}
