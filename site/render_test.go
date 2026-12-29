package site

import (
	"html/template"
	"io"
	"log/slog"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/gorilla/sessions"
)

func TestRenderConcurrentData(t *testing.T) {
	server := &Server{
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Sessions: sessions.NewCookieStore([]byte("test")),
	}
	server.Templates = template.Must(template.New("").
		Funcs(template.FuncMap{"Data": func() any { return nil }}).
		New("page.html").Parse(`{{ range .Items }}{{ if ne Data.ID $.ID }}wrong{{ end }}{{ end }}`))

	var wg sync.WaitGroup
	for id := range 8 {
		wg.Go(func() {
			for range 200 {
				w := httptest.NewRecorder()
				context := server.Context(w, httptest.NewRequest("GET", "/", nil))
				context.Data["ID"] = strconv.Itoa(id)
				context.Data["Items"] = make([]int, 50)
				context.Render("page")
				if w.Body.Len() > 0 {
					t.Errorf("request %d rendered data from another request", id)
					return
				}
			}
		})
	}
	wg.Wait()
}
