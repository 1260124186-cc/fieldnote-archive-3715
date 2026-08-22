package httpapi_test

import (
	"testing"

	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/store"
)

func TestStoreEmptyListViewIsRepresentable(t *testing.T) {
	view, err := store.New().ListView("", domain.StatusPending)
	if err != nil {
		t.Fatal(err)
	}
	if view == nil || view.Rows == nil {
		t.Fatalf("expected non-nil empty list view, got %#v", view)
	}
	if len(view.Rows) != 0 {
		t.Fatalf("expected no rows, got %d", len(view.Rows))
	}
}
