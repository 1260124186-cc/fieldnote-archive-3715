package httpapi_test

import (
	"bytes"
	"encoding/json"
	"example.com/fieldnote-archive/internal/httpapi"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestObservationQueryDoesNotReusePreviousStatus(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	for _, species := range []string{"owl", "fox"} {
		c := httptest.NewRecorder()
		h.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"ridge","species":"`+species+`","count":1}`)))
		if c.Code != 201 {
			t.Fatal(c.Code)
		}
	}
	c := httptest.NewRecorder()
	h.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/api/observations/1/review", bytes.NewBufferString(`{"reviewer":"sam","decision":"approved","comment":"ok"}`)))
	if c.Code != 200 {
		t.Fatal(c.Code)
	}
	q1 := httptest.NewRecorder()
	h.ServeHTTP(q1, httptest.NewRequest(http.MethodGet, "/api/observations?site=ridge&status=approved", nil))
	if q1.Code != 200 {
		t.Fatal(q1.Code)
	}
	q2 := httptest.NewRecorder()
	h.ServeHTTP(q2, httptest.NewRequest(http.MethodGet, "/api/observations?site=ridge", nil))
	var rows []map[string]any
	_ = json.NewDecoder(q2.Body).Decode(&rows)
	if len(rows) != 2 {
		t.Fatalf("expected both records, got %d", len(rows))
	}
}

func TestObservationQueryDoesNotReusePreviousSite(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	for _, site := range []string{"ridge", "meadow"} {
		c := httptest.NewRecorder()
		h.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"`+site+`","species":"owl","count":1}`)))
		if c.Code != 201 {
			t.Fatal(c.Code)
		}
	}
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/api/observations?site=ridge", nil))
	if first.Code != 200 {
		t.Fatal(first.Code)
	}
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/api/observations", nil))
	var rows []map[string]any
	_ = json.NewDecoder(second.Body).Decode(&rows)
	if len(rows) != 2 {
		t.Fatalf("expected observations from every site, got %d", len(rows))
	}
}
