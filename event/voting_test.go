package event

import "testing"

func TestParseScore(t *testing.T) {
	if score, err := parseScore("3.5"); err != nil || score != 3.5 {
		t.Errorf("got %v, %v", score, err)
	}
	for _, s := range []string{"", "abc", "NaN", "nan"} {
		if score, err := parseScore(s); err == nil {
			t.Errorf("parseScore(%q) = %v, expected an error", s, score)
		}
	}
}
