package datastoredb

import (
	"crypto/rand"
	"os"
	"strings"
	"sync"
	"testing"

	"cloud.google.com/go/datastore"

	"github.com/adinfinit/jamvote/auth"
	"github.com/adinfinit/jamvote/event"
	"github.com/adinfinit/jamvote/user"
)

// newTestDB connects to the emulator, see "make emulator".
func newTestDB(t *testing.T) *DB {
	if os.Getenv("DATASTORE_EMULATOR_HOST") == "" {
		t.Skip("DATASTORE_EMULATOR_HOST not set")
	}
	client, err := datastore.NewClient(t.Context(), "jamvote-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &DB{Client: client}
}

func TestUserUpdateVisibleByCredentials(t *testing.T) {
	users := newTestDB(t).Users(t.Context())

	cred := &auth.Credentials{ID: rand.Text(), Provider: "test"}
	if _, err := users.Create(cred, &user.User{Name: "Old", Admin: true}); err != nil {
		t.Fatal(err)
	}

	u, err := users.ByCredentials(cred)
	if err != nil {
		t.Fatal(err)
	}
	u.Name, u.Admin = "New", false
	if err := users.Update(u); err != nil {
		t.Fatal(err)
	}

	u, err = users.ByCredentials(cred)
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "New" || u.Admin {
		t.Errorf("got stale user %+v", u)
	}
}

func TestCreateIncompleteBallotsConcurrently(t *testing.T) {
	events := newTestDB(t).Events(t.Context())

	eventid := event.EventID(strings.ToLower(rand.Text()))
	for range 6 {
		team := &event.Team{Name: "Team"}
		team.Game.Name = "Game"
		team.Game.Link.Jam = "https://example.com"
		if _, err := events.CreateTeam(eventid, team); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup
	for voter := user.UserID(1); voter <= 8; voter++ {
		wg.Go(func() {
			_, _, err := events.CreateIncompleteBallots(eventid, voter)
			if err != nil {
				return // too much contention, the user sees an error and can retry
			}
			ballots, err := events.UserBallots(eventid, voter)
			if err != nil {
				t.Error(err)
			}
			if len(ballots) != 3 {
				t.Errorf("voter %v has %d ballots, expected 3", voter, len(ballots))
			}
		})
	}
	wg.Wait()
}
