package httpapi_test

import (
	"bytes"
	"context"
	"example.com/fieldnote-archive/internal/httpapi"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCanceledSummaryStopsBeforeCompleting(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	c := httptest.NewRecorder()
	h.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"ridge","species":"owl","count":1}`)))
	if c.Code != 201 {
		t.Fatal(c.Code)
	}
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/observations/1/review", bytes.NewBufferString(`{"reviewer":"sam","decision":"approved","comment":"ok"}`)))
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/api/summaries/ridge", nil).WithContext(ctx)
	out := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { h.ServeHTTP(out, req); close(done) }()
	time.Sleep(12 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(250 * time.Millisecond):
		t.Fatal("summary ignored cancellation")
	}
	if out.Code != 499 {
		t.Fatalf("expected 499, got %d", out.Code)
	}
}
