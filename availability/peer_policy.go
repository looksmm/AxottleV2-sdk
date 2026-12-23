package availability

import (
	"slices"
	"strings"
)

const (
	AllCountries      = "all"
	SelectedCountries = "selected"
	Required          = "required"
	Statistics        = "statistics"
)

// PeerPolicy belongs to the target. An explicit source ID wins over the
// source's registered country. The zero value keeps every check mandatory.
type PeerPolicy struct {
	Mode      string            `json:"mode"`
	Countries []string          `json:"countries"`
	Overrides map[string]string `json:"overrides"`
}

func CountryCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' || code == "XX" || code == "ZZ" {
		return ""
	}
	return code
}

func (p PeerPolicy) Valid() bool {
	if p.Mode != AllCountries && p.Mode != SelectedCountries || (p.Mode == SelectedCountries) != (len(p.Countries) > 0) {
		return false
	}
	seen := map[string]bool{}
	for _, c := range p.Countries {
		if c == "" || CountryCode(c) != c || seen[c] {
			return false
		}
		seen[c] = true
	}
	for id, mode := range p.Overrides {
		if !peerSource(id) || mode != Required && mode != Statistics {
			return false
		}
	}
	return true
}

func peerSource(id string) bool { return id != "" && id != "core" && id != "xray" }

func (p PeerPolicy) StatisticsOnly(id, country string) bool {
	if !peerSource(id) {
		return false
	}
	if v, ok := p.Overrides[id]; ok {
		return v == Statistics
	}
	c := CountryCode(country)
	return p.Mode == SelectedCountries && len(p.Countries) > 0 && c != "" && !slices.Contains(p.Countries, c)
}

// ConfigurePeers attaches the project inventory for this round. Neither the
// policy nor the roster is copied into raw readings or history.
func (s *State) ConfigurePeers(policy PeerPolicy, countries map[string]string) {
	if !policy.Valid() {
		policy = PeerPolicy{}
	}
	s.peerPolicy = policy
	s.countries = countries
}

// PeerStatistics accompanies the signal atomically, including through the
// read-only Watch summary view. Only fresh conclusive samples count here.
type PeerStatistics struct {
	Sources []string `json:"sources,omitempty"`
	OK      int      `json:"ok"`
	Total   int      `json:"total"`
}

func (s Signal) StatisticsOnly(id string) bool {
	if s.Statistics == nil || !peerSource(id) {
		return false
	}
	_, ok := slices.BinarySearch(s.Statistics.Sources, id)
	return ok
}
