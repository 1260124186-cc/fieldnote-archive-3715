package httpapi

import (
	"example.com/fieldnote-archive/internal/domain"
	"net/http"
	"strconv"
	"strings"
)

type observationFilter struct {
	window domain.ObservationWindow
}

func observationListFilter(r *http.Request) observationFilter {
	q := r.URL.Query()
	window := domain.NewObservationWindow(
		strings.TrimSpace(q.Get("site")),
		domain.ObservationStatus(strings.TrimSpace(q.Get("status"))),
	)
	// The list must show the complete set of records for a site, in creation
	// order, starting from the first observation. Default the offset to 0 so
	// the earliest record is never skipped by the pagination window.
	window.Offset = 0
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		if offset, err := strconv.Atoi(raw); err == nil {
			window.Offset = offset
		}
	}
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if limit, err := strconv.Atoi(raw); err == nil {
			window.Limit = limit
		}
	}
	return observationFilter{window: window}
}
