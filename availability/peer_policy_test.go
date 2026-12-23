package availability

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/looksmm/AxottleV2-sdk/healthpolicy"
)

func TestPeerPolicy(t *testing.T) {
	policy := PeerPolicy{Mode: SelectedCountries, Countries: []string{"RU", "SE"}, Overrides: map[string]string{"a": Statistics, "b": Required}}
	if !policy.Valid() {
		t.Fatal(policy)
	}
	for _, c := range []struct {
		id, country string
		stats       bool
	}{
		{"a", "RU", true}, {"b", "FI", false}, {"c", " se ", false}, {"c", "FI", true}, {"d", "", false}, {"d", "ZZ", false}, {"d", "123", false},
		{"core", "FI", false}, {"xray", "FI", false},
	} {
		if policy.StatisticsOnly(c.id, c.country) != c.stats || (PeerPolicy{}).StatisticsOnly(c.id, c.country) {
			t.Error(c)
		}
	}
	for _, p := range []PeerPolicy{
		{}, {Mode: SelectedCountries}, {Mode: AllCountries, Countries: []string{"US"}}, {Mode: SelectedCountries, Countries: []string{"RU", "RU"}},
		{Mode: SelectedCountries, Countries: []string{"ru"}}, {Mode: SelectedCountries, Countries: []string{""}},
		{Mode: AllCountries, Overrides: map[string]string{"xray": Statistics}}, {Mode: AllCountries, Overrides: map[string]string{"core": Statistics}},
		{Mode: AllCountries, Overrides: map[string]string{"a": "stop"}},
	} {
		if p.Valid() {
			t.Error(p)
		}
	}
}

func TestOptionalReadingsAreNotHealthEvidence(t *testing.T) {
	now := time.Unix(10000, 0)
	p := healthpolicy.Default()
	p.Peers, p.Front, p.Failures = true, true, 1
	names := map[string]string{"a": "A", "b": "B", "c": "C"}
	countries := map[string]string{"a": "FI", "b": "RU", "c": "US"}
	policy := PeerPolicy{Mode: SelectedCountries, Countries: []string{"RU"}}
	s := State{}
	s.ConfigurePeers(policy, countries)
	failure := Reading{Sample: Sample{Code: "tcp"}, At: now.Unix(), Total: 1}
	good := Reading{Sample: Sample{Code: "ok", HTTP: 204}, At: now.Unix(), Total: 1, OK: 1}
	s.Add("a", failure, p)
	s.Add("c", good, p)
	s.RefreshReadings(now, p, names)
	if s.Signal.Status != "unknown" {
		t.Fatal("only optional results", s.Signal)
	}
	s.Add("b", good, p)
	s.RefreshReadings(now, p, names)
	stats := s.Signal.Statistics
	if s.Signal.Status != "ok" || s.Signal.Percent != 100 || !s.Sources["a"].Alarm || stats == nil || stats.OK != 1 || stats.Total != 2 || !slices.Equal(stats.Sources, []string{"a", "c"}) {
		t.Fatal(s)
	}
	raw, err := json.Marshal(s.Signal)
	var got Signal
	if err != nil || json.Unmarshal(raw, &got) != nil || !got.StatisticsOnly("a") || got.StatisticsOnly("b") {
		t.Fatal(string(raw))
	}
	for _, key := range []string{"core", "xray", "b"} {
		check := State{}
		check.ConfigurePeers(policy, countries)
		check.Add("a", failure, p)
		check.Add(key, failure, p)
		check.RefreshReadings(now, p, names)
		if check.Signal.Status != "incident" || check.Signal.StatisticsOnly(key) {
			t.Error(key, check.Signal)
		}
	}
	s.ConfigurePeers(PeerPolicy{Mode: AllCountries}, countries)
	s.RefreshReadings(now, p, names)
	if s.Signal.Status != "incident" || s.Signal.Statistics != nil {
		t.Fatal("restored policy", s.Signal)
	}
	s.ConfigurePeers(policy, countries)
	later := now.Add(time.Hour)
	good.At = later.Unix()
	s.Add("b", good, p)
	s.RefreshReadings(later, p, names)
	if s.Signal.Status != "ok" || !s.Sources["a"].Stale || s.Signal.Statistics.Total != 0 {
		t.Fatal("stale optional peers", s.Signal)
	}
}
