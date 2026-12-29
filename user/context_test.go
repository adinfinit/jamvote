package user

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"

	"github.com/adinfinit/jamvote/auth"
	"github.com/adinfinit/jamvote/site"
)

type failingDB struct{ Repo }

func (db failingDB) Users(context.Context) Repo { return db }

func (db failingDB) ByCredentials(*auth.Credentials) (*User, error) {
	return nil, errors.New("unavailable")
}

func TestCurrentUserDatabaseError(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := sessions.NewCookieStore([]byte("test"))
	server := &Server{
		Site: &site.Server{Log: log, Sessions: store},
		DB:   failingDB{},
		Auth: auth.NewService(log, "", nil, store),
	}

	r := httptest.NewRequest("GET", "/", nil)
	session, _ := store.Get(r, site.DefaultSessionName)
	session.Values["auth_provider"] = "google"
	session.Values["auth_id"] = "1"

	context := server.Context(httptest.NewRecorder(), r)
	if context.CurrentUser != nil {
		t.Errorf("got user %+v", context.CurrentUser)
	}
}
