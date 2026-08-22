package domain

// ObservationWindow describes the list filter and optional page boundaries.
type ObservationWindow struct {
	Site   string
	Status ObservationStatus
	Offset int
	Limit  int
}

func NewObservationWindow(site string, status ObservationStatus) ObservationWindow {
	return ObservationWindow{Site: site, Status: status}
}

func (w ObservationWindow) Matches(o Observation) bool {
	if w.Site != "" && o.Site != w.Site {
		return false
	}
	return w.Status == "" || o.Status == w.Status
}

func (w ObservationWindow) Apply(rows []Observation) []Observation {
	start := w.Offset
	if start < 0 {
		start = 0
	}
	if start >= len(rows) {
		return rows[:0]
	}
	end := len(rows)
	if w.Limit > 0 && start+w.Limit < end {
		end = start + w.Limit
	}
	return rows[start:end]
}
