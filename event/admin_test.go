package event

import "testing"

func TestParsePercentage(t *testing.T) {
	for s, want := range map[string]float64{"": 0, "0": 0, "12.5": 12.5, "100": 100} {
		if got, err := parsePercentage(s); err != nil || got != want {
			t.Errorf("parsePercentage(%q) = %v, %v", s, got, err)
		}
	}
	for _, s := range []string{"-1", "101", "NaN", "Inf", "x"} {
		if got, err := parsePercentage(s); err == nil {
			t.Errorf("parsePercentage(%q) = %v, expected an error", s, got)
		}
	}
}
