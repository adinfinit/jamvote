package event

import (
	"errors"
	"net/url"
	"slices"
	"testing"

	"github.com/adinfinit/jamvote/user"
)

type fakeUsers struct {
	user.Repo
	users []*user.User
	err   error
}

func (repo *fakeUsers) List() ([]*user.User, error) { return repo.users, repo.err }

type fakeEvents struct {
	Repo
	saved *Team
}

func (repo *fakeEvents) UpdateTeam(_ EventID, team *Team) error {
	repo.saved = team
	return nil
}

// editTeam submits the team edit form and returns the saved team, or nil when it wasn't saved.
func editTeam(t *testing.T, event *Event, team *Team, users *fakeUsers, currentUser *user.User, names ...string) *Team {
	form := url.Values{"Team.Name": {"Team"}}
	for i, name := range names {
		form.Set("Team.Member["+string(rune('0'+i))+"]", name)
	}
	context, _ := newTestContext(t, currentUser, "POST", form.Encode())
	events := &fakeEvents{}
	context.Event, context.Team = event, team
	context.Data["Event"], context.Data["Team"] = event, team
	context.Users, context.Events = users, events
	(&Server{}).EditTeam(context)
	return events.saved
}

func TestEditTeamLinksMembers(t *testing.T) {
	users := &fakeUsers{users: []*user.User{
		{ID: 1, Name: "Alex"}, {ID: 2, Name: "Alex"}, {ID: 3, Name: "Alex"}, {ID: 4, Name: "Sam"},
	}}

	for _, test := range []struct {
		name    string
		current []Member
		editor  *user.User
		form    []string
		want    []user.UserID
	}{
		{"keeps member", []Member{{2, "Alex"}}, users.users[1], []string{"Alex", "Sam"}, []user.UserID{2, 4}},
		{"keeps members with same name", []Member{{3, "Alex"}, {2, "Alex"}}, users.users[1], []string{"Alex", "Alex"}, []user.UserID{3, 2}},
		{"keeps renamed member", []Member{{4, "Old"}}, users.users[3], []string{"Old"}, []user.UserID{4}},
		{"prefers current user", []Member{{0, "Alex"}}, &user.User{ID: 3, Name: "Alex", Admin: true}, []string{"Alex"}, []user.UserID{3}},
		{"doesn't guess", []Member{{4, "Sam"}}, users.users[3], []string{"Sam", "Alex"}, []user.UserID{4, 0}},
		{"links unlinked", []Member{{2, "Alex"}, {0, "Sam"}}, users.users[1], []string{"Alex", "Sam"}, []user.UserID{2, 4}},
	} {
		t.Run(test.name, func(t *testing.T) {
			team := editTeam(t, &Event{ID: "x"}, &Team{ID: 1, Members: test.current}, users, test.editor, test.form...)
			if team == nil {
				t.Fatal("team was not saved")
			}
			var got []user.UserID
			for _, member := range team.Members {
				got = append(got, member.ID)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestEditTeamWithoutUsers(t *testing.T) {
	editor := &user.User{ID: 4, Name: "Sam"}
	team := &Team{ID: 1, Members: []Member{{4, "Sam"}}}
	if saved := editTeam(t, &Event{ID: "x"}, team, &fakeUsers{err: errors.New("unavailable")}, editor, "Sam"); saved != nil {
		t.Errorf("team was saved with members %v", saved.Members)
	}
}

func TestEditTeamVotingMembers(t *testing.T) {
	users := &fakeUsers{users: []*user.User{{ID: 1, Name: "Alex"}, {ID: 2, Name: "Sam"}}}
	members := []Member{{1, "Alex"}, {2, "Sam"}}

	team := editTeam(t, &Event{ID: "x"}, &Team{Members: members}, users, users.users[0], "Alex")
	if team.IsOwnVote(2) {
		t.Error("left before voting, but the vote is not counted")
	}

	team = editTeam(t, &Event{ID: "x", Voting: true}, &Team{Members: members}, users, users.users[0], "Alex")
	if !team.IsOwnVote(1) || !team.IsOwnVote(2) {
		t.Error("left during voting, but the vote is counted")
	}

	team = editTeam(t, &Event{ID: "x", Voting: true}, team, users, users.users[0], "Alex")
	if !team.IsOwnVote(2) {
		t.Error("voting member was lost by a later edit")
	}

	// Adding and removing someone must not discard their vote.
	for _, members := range [][]Member{{{1, "Alex"}}, {{0, "Unlinked"}}} {
		event, admin := &Event{ID: "x", Voting: true}, &user.User{ID: 9, Admin: true}
		team = editTeam(t, event, &Team{Members: members}, users, admin, "Alex", "Sam")
		if !team.IsOwnVote(2) {
			t.Error("current member's vote is counted")
		}
		team = editTeam(t, event, team, users, admin, "Alex")
		if team.IsOwnVote(2) {
			t.Error("vote was discarded by adding and removing the voter")
		}
	}
}
