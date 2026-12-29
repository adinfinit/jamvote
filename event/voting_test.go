package event

import "testing"

func TestResultsByScore(t *testing.T) {
	// The input order is the combined ranking. Judges scored teams 1 and 3 equally.
	var results []*TeamResult
	for _, score := range []float64{3, 4, 3, 0, 0, 5} {
		r := &TeamResult{Team: &Team{}, Ballots: []*Ballot{{Completed: true}}}
		r.JudgeAverage.Overall.Score = score
		results = append(results, r)
	}
	results[3].Ballots = nil // No votes should follow a real zero.
	results[5].Game.Noncompeting = true

	rows := resultsByScore(results, func(r *TeamResult) float64 {
		return r.JudgeAverage.Overall.Score
	})
	for i, rank := range []int{2, 1, 3, 5, 4, 6} {
		if rows[i].Rank != rank || rows[i].TeamResult != results[rank-1] {
			t.Errorf("row %d: got rank %d, want the team ranked %d", i, rows[i].Rank, rank)
		}
	}
}
