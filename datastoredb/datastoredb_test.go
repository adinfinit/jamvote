package datastoredb

import (
	"crypto/rand"
	"os"
	"testing"

	"cloud.google.com/go/datastore"

	"github.com/adinfinit/jamvote/auth"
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
