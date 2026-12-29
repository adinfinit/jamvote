package event

import (
	"testing"

	"cloud.google.com/go/datastore"

	"github.com/adinfinit/jamvote/user"
)

func TestCommentsNotIndexed(t *testing.T) {
	props, err := datastore.SaveStruct(&Ballot{Aspects: DefaultAspects})
	if err != nil {
		t.Fatal(err)
	}

	comments := 0
	for _, aspect := range props {
		entity, ok := aspect.Value.(*datastore.Entity)
		if !ok {
			continue
		}
		for _, prop := range entity.Properties {
			if prop.Name == "Comment" {
				comments++
				if !prop.NoIndex {
					t.Errorf("%s.Comment is indexed, long comments cannot be saved", aspect.Name)
				}
			}
		}
	}
	if comments != len(AspectNames) {
		t.Errorf("found %d comments, expected %d", comments, len(AspectNames))
	}
}

func TestAverageScoresJudges(t *testing.T) {
	const jammer, judge = 1, 2
	event := &Event{JudgePercentage: 25, Judges: []user.UserID{judge}}
	vote := func(voter user.UserID, score float64) *Ballot {
		return &Ballot{Voter: voter, Completed: true, Aspects: Aspects{Overall: Aspect{Score: score}}}
	}

	for _, test := range []struct {
		name    string
		ballots []*Ballot
		want    float64
	}{
		{"none", nil, 0},
		{"both", []*Ballot{vote(jammer, 4), vote(judge, 2)}, 3.5},
		{"only jammers", []*Ballot{vote(jammer, 4)}, 4},
		{"only judges", []*Ballot{vote(judge, 2)}, 2},
	} {
		final, _, _ := AverageScores(test.ballots, event)
		if final.Overall.Score != test.want {
			t.Errorf("%s: got %v, want %v", test.name, final.Overall.Score, test.want)
		}
	}
}
