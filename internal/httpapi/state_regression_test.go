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

func TestFreshQueryWithoutFiltersIsAllowed(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	q := httptest.NewRecorder()
	h.ServeHTTP(q, httptest.NewRequest(http.MethodGet, "/api/observations", nil))
	if q.Code != 200 {
		t.Fatal(q.Code)
	}
}
