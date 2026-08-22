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
	"sync"
	"testing"
)

func TestConcurrentObservationIngestKeepsCompleteRecords(t *testing.T) {
	s := store.New()
	h := httpapi.New(ingest.New(s), review.New(s), query.New(s)).Handler()
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 2; j++ {
				req := httptest.NewRequest(http.MethodPost, "/api/observations", bytes.NewBufferString(`{"site":" Ridge ","species":" Sparrow ","count":2}`))
				out := httptest.NewRecorder()
				h.ServeHTTP(out, req)
				if out.Code != 201 {
					t.Errorf("create status %d: %s", out.Code, out.Body.String())
				}
			}
		}()
	}
	wg.Wait()
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "/api/observations", nil))
	if out.Code != 200 {
		t.Fatal(out.Code)
	}
	var rows []map[string]any
	if err := json.NewDecoder(out.Body).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != workers*2 {
		t.Fatalf("expected %d records, got %d", workers*2, len(rows))
	}
	for i, row := range rows {
		if row["site"] != "ridge" || row["species"] != "sparrow" || int(row["count"].(float64)) != 2 {
			t.Fatalf("row %d was not preserved: %+v", i, row)
		}
		if i > 0 && int64(rows[i-1]["id"].(float64)) > int64(row["id"].(float64)) {
			t.Fatalf("records are not stable: %+v", rows)
		}
	}
}
