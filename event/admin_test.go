package event

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/sessions"

	"github.com/adinfinit/jamvote/site"
	"github.com/adinfinit/jamvote/user"
)

// newTestContext creates a context that uses the actual templates.
func newTestContext(t *testing.T, currentUser *user.User, method, form string) (*Context, *httptest.ResponseRecorder) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := site.NewServer(log, sessions.NewCookieStore([]byte("test")), "../static", "../templates/**/*.html")
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(method, "/", strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	context := &Context{Context: &user.Context{Context: server.Context(w, r), CurrentUser: currentUser}}
	context.Data["CurrentUser"] = currentUser
	return context, w
}

func TestEditEventShowsLocalTime(t *testing.T) {
	context, w := newTestContext(t, &user.User{ID: 1, Admin: true}, "GET", "")
	context.Event = &Event{ID: "x", StartTime: time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)}
	context.Data["Event"] = context.Event

	(&Server{}).EditEvent(context)
	if want := `value="2026-07-01T12:00"`; !strings.Contains(w.Body.String(), want) {
		t.Errorf("start time is not in local time, expected %s", want)
	}
}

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
