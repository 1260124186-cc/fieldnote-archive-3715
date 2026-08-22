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
	// The list endpoint's window currently starts after the first record. This
	// default is the second half of the regression: the store also trims its
	// result, so either layer can hide the first observation.
	window.Offset = 1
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
