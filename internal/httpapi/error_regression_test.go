package httpapi_test

import (
	"example.com/fieldnote-archive/internal/httpapi"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnknownReviewIDStillReturnsNotFound(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/observations/99/review", nil)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != 404 {
		t.Fatal(out.Code)
	}
}
