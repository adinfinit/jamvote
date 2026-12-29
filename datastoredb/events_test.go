package datastoredb

import (
	"testing"

	"github.com/adinfinit/jamvote/event"
	"github.com/adinfinit/jamvote/user"
)

func TestTeamResultsExcludeOwnVotes(t *testing.T) {
	team := &event.Team{ID: 1, Members: []event.Member{{ID: 1}}, VotingMembers: []user.UserID{2}}
	var ballots []*event.Ballot
	for voter := user.UserID(1); voter <= 3; voter++ {
		ballots = append(ballots, &event.Ballot{Voter: voter, Team: 1, Completed: true})
	}

	result := createTeamResults([]*event.Team{team}, ballots)[0]
	if len(result.Ballots) != 1 || result.Ballots[0].Voter != 3 {
		t.Errorf("expected only the vote from user 3, got %v", result.Ballots)
	}
	if len(result.MemberBallots) != 2 {
		t.Errorf("got %d member ballots, expected 2", len(result.MemberBallots))
	}
}
