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

func TestKnownSiteWithoutApprovedRowsReturnsEmptySummary(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	c := httptest.NewRecorder()
	h.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"ridge","species":"owl","count":1}`)))
	if c.Code != 201 {
		t.Fatal(c.Code)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/api/summaries/ridge", nil))
	if out.Code != 200 {
		t.Fatalf("expected 200 got %d body=%s", out.Code, out.Body.String())
	}
	var v map[string]any
	if err := json.NewDecoder(out.Body).Decode(&v); err != nil {
		t.Fatal(err)
	}
	if v["total"] != float64(0) {
		t.Fatalf("unexpected %v", v)
	}
	if species, ok := v["species"].(map[string]any); !ok || species == nil || len(species) != 0 {
		t.Fatalf("expected empty species object, got %#v", v["species"])
	}
}
