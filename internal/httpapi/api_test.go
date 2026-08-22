package httpapi

import (
	"bytes"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIObservationFlow(t *testing.T) {
	s := store.New()
	h := New(ingest.New(s), review.New(s), query.New(s)).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"ridge","species":"sparrow","count":2,"observed_at":"2026-08-22T09:00:00Z"}`))
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != 201 {
		t.Fatal(res.Code, res.Body.String())
	}
}
