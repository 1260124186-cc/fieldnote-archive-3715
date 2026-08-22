package domain

type Summary struct {
	Site        string         `json:"site"`
	Total       int            `json:"total"`
	Species     map[string]int `json:"species"`
	GeneratedAt string         `json:"generated_at"`
	Revision    uint64         `json:"revision"`
}

func (s Summary) HasSpecies(name string) bool { _, ok := s.Species[name]; return ok }
func (s Summary) SpeciesCount() int           { return len(s.Species) }
func NewEmptySummary(site string) *Summary    { return &Summary{Site: site, Species: map[string]int{}} }
