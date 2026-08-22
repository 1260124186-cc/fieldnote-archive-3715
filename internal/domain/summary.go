package domain

import "context"

// ContextError centralizes the cancellation check used while assembling a summary.
// Callers should pass the request context all the way through the query stack.
func ContextError(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

type Summary struct {
	Site        string         `json:"site"`
	Total       int            `json:"total"`
	Species     map[string]int `json:"species"`
	GeneratedAt string         `json:"generated_at"`
	Revision    uint64         `json:"revision"`
}

func (s Summary) HasSpecies(name string) bool { _, ok := s.Species[name]; return ok }
func (s Summary) SpeciesCount() int           { return len(s.Species) }
