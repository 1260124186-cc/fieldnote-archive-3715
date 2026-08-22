package httpapi

import (
	"encoding/json"
	"errors"
	"example.com/fieldnote-archive/internal/domain"
	"example.com/fieldnote-archive/internal/ingest"
	"example.com/fieldnote-archive/internal/query"
	"example.com/fieldnote-archive/internal/review"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type API struct {
	ingest *ingest.Service
	review *review.Service
	query  *query.Service
}

func New(i *ingest.Service, r *review.Service, q *query.Service) *API {
	return &API{ingest: i, review: r, query: q}
}
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", a.health)
	mux.HandleFunc("/api/observations", a.observations)
	mux.HandleFunc("/api/observations/", a.reviewObservation)
	mux.HandleFunc("/api/summaries/", a.summary)
	return mux
}
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"service": "fieldnote-archive", "status": "ok"})
}
func (a *API) observations(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		site := strings.TrimSpace(r.URL.Query().Get("site"))
		status := domain.ObservationStatus(r.URL.Query().Get("status"))
		rows, err := a.query.List(site, status)
		if err != nil {
			writeError(w, 400, err)
			return
		}
		writeJSON(w, 200, rows)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	var o domain.Observation
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		writeError(w, 400, err)
		return
	}
	if o.ObservedAt.IsZero() {
		o.ObservedAt = time.Now().UTC()
	}
	out, err := a.ingest.Submit(o)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	writeJSON(w, 201, out)
}
func (a *API) reviewObservation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, errors.New("method not allowed"))
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeError(w, 404, domain.ErrNotFound)
		return
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	var rev domain.Review
	if err := json.NewDecoder(r.Body).Decode(&rev); err != nil {
		writeError(w, 400, err)
		return
	}
	rev.ObservationID = id
	out, err := a.review.Apply(rev)
	if err != nil {
		code := 409
		if errors.Is(err, domain.ErrNotFound) {
			code = 404
		}
		writeError(w, code, err)
		return
	}
	writeJSON(w, 200, out)
}
func (a *API) summary(w http.ResponseWriter, r *http.Request) {
	site := strings.TrimPrefix(r.URL.Path, "/api/summaries/")
	sum, err := a.query.SummaryView(site)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, 404, err)
			return
		}
		writeError(w, 500, err)
		return
	}
	if sum == nil {
		sum = domain.NewEmptySummary(site)
	}
	writeJSON(w, 200, sum)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
