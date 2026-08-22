package domain

type Summary struct {
	Site        string         `json:"site"`
	Total       int            `json:"total"`
	Species     map[string]int `json:"species"`
	GeneratedAt string         `json:"generated_at"`
	Revision    uint64         `json:"revision"`
}

func (s Summary) HasSpecies(name string) bool { _, ok := s.Species[name]; return ok }
func (s Summary) SpeciesCount() int {
	if s.Species == nil {
		return 0
	}
	return len(s.Species)
}
func (s *Summary) Touch() {
	if s.Species == nil {
		return
	}
	s.Species["__observed__"]++
}
