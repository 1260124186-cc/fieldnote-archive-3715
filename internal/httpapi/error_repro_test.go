package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/fieldnote-archive/internal/httpapi"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"example.com/fieldnote-archive/internal/store"
)

func TestDuplicateReviewPreservesConflictHTTPStatus(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	create := httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":"ridge","species":"owl","count":1}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, create)
	if rec.Code != 201 {
		t.Fatal(rec.Code)
	}
	body := `{"reviewer":"sam","decision":"approved","comment":"complete"}`
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/observations/1/review", bytes.NewBufferString(body))
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if i == 1 && (out.Code != 409 || !strings.Contains(out.Body.String(), "observation state conflict")) {
			t.Fatalf("unexpected duplicate response %d %s", out.Code, out.Body.String())
		}
	}
	invalid := httptest.NewRequest(http.MethodPost, "/api/observations/1/review", bytes.NewBufferString(`{"reviewer":"sam","decision":"unknown","comment":"bad"}`))
	invalidOut := httptest.NewRecorder()
	h.ServeHTTP(invalidOut, invalid)
	if invalidOut.Code != 500 || !strings.Contains(invalidOut.Body.String(), "unsupported decision") {
		t.Fatalf("unexpected invalid review response %d %s", invalidOut.Code, invalidOut.Body.String())
	}
}
