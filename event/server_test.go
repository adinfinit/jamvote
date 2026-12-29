package event

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDestructiveRoutesRequirePost(t *testing.T) {
	router := http.NewServeMux()
	(&Server{}).Register(router)

	for _, path := range []string{
		"/event/x/linking-approve-all",
		"/event/x/team/1/delete",
	} {
		if _, pattern := router.Handler(httptest.NewRequest("GET", path, nil)); pattern != "/" {
			t.Errorf("GET %s is handled by %q", path, pattern)
		}
		if _, pattern := router.Handler(httptest.NewRequest("POST", path, nil)); pattern == "/" {
			t.Errorf("POST %s has no handler", path)
		}
	}
}
