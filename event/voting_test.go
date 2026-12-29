package event

import (
	"math/rand/v2"
	"testing"
)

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

func TestSortByRank(t *testing.T) {
	result := func(id TeamID, name string, score float64, noncompeting bool) *TeamResult {
		return &TeamResult{
			Team:    &Team{ID: id, Name: name, Game: Game{Noncompeting: noncompeting}},
			Average: Aspects{Overall: Aspect{Score: score}},
		}
	}
	results := []*TeamResult{
		result(1, "Z", 4, false),
		result(2, "Team 2", 3, false),
		result(3, "Team 10", 3, false),
		result(4, "Team 10", 3, false),
		result(5, "A", 5, true),
	}

	for range 20 {
		rand.Shuffle(len(results), func(i, k int) { results[i], results[k] = results[k], results[i] })
		sortByRank(results)
		for i, result := range results {
			if result.Team.ID != TeamID(i+1) {
				t.Fatalf("team %v is at position %d", result.Team.ID, i+1)
			}
		}
	}
}
