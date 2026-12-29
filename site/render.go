package site

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"rsc.io/markdown"
)

// APTLocation is the location where times are handled.
var APTLocation *time.Location

func init() {
	var err error
	APTLocation, err = time.LoadLocation("Europe/Tallinn")
	if err != nil {
		panic(err)
	}
}

// InputTimeLayout is the time layout used by datetime-local inputs.
const InputTimeLayout = "2006-01-02T15:04"

// templatesDir extracts the base directory from a glob pattern.
func templatesDir(glob string) string {
	dir := glob
	for _, ch := range []string{"*", "?", "["} {
		if i := strings.Index(dir, ch); i >= 0 {
			dir = dir[:i]
		}
	}
	return filepath.Dir(dir)
}

// renderMarkdown converts markdown text to HTML.
func renderMarkdown(s string) template.HTML {
	var p markdown.Parser
	doc := p.Parse(s)
	return template.HTML(markdown.ToHTML(doc))
}

// parseTemplates parses all templates matching the glob pattern.
func (server *Server) parseTemplates(glob string) (*template.Template, error) {
	dir := templatesDir(glob)

	t := template.New("")
	t = t.Funcs(template.FuncMap{
		"Data": func() any { return nil },
		"formatDateTime": func(t *time.Time) string {
			// TODO: use event location
			return t.In(APTLocation).Format("2006-01-02 15:04:05 MST")
		},
		"formatRFC": func(t time.Time) string {
			return t.In(APTLocation).Format(time.RFC3339)
		},
		"formatInputTime": func(t time.Time) string {
			return t.In(APTLocation).Format(InputTimeLayout)
		},
		"formatDate": func(t time.Time) string {
			return t.In(APTLocation).Format("Jan 2, 2006")
		},
		"paragraphs": func(s string) []string {
			s = strings.Replace(s, "\r", "", -1)
			return strings.Split(s, "\n\n")
		},
		"ServerStartTime": func() string {
			return server.Start.Format("20060102T150405")
		},
		// hack to work around isZero
		"isValidTime": IsValidTime,

		"violinLeft":  violinLeft,
		"violinRight": violinRight,

		"averageViolinScore": func(min, max float64, xs any) float64 {
			if x, ok := xs.(float64); ok {
				return 100 - 100*(x-min)/(max-min)
			}
			if xs, ok := xs.([]float64); ok {
				if len(xs) == 0 {
					return 50
				}
				t := 0.0
				for _, x := range xs {
					t += x
				}
				a := t / float64(len(xs))
				return 100 - 100*(a-min)/(max-min)
			}

			return -100
		},
		"cat": func(xs ...any) string {
			var s strings.Builder
			fmt.Fprint(&s, xs...)
			return s.String()
		},
		"add": func(a, b any) float64 {
			return toFloat(a) + toFloat(b)
		},
		"sub": func(a, b any) float64 {
			return toFloat(a) - toFloat(b)
		},
		"mul": func(a, b any) float64 {
			return toFloat(a) * toFloat(b)
		},
		"div": func(a, b any) float64 {
			return toFloat(a) / toFloat(b)
		},
		"sequence1": func(count int) []int {
			xs := make([]int, count)
			for i := range xs {
				xs[i] = i + 1
			}
			return xs
		},
		"hasPrefix": strings.HasPrefix,
		"markdown":  renderMarkdown,
		"markdownFile": func(name string) (template.HTML, error) {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return "", err
			}
			return renderMarkdown(string(data)), nil
		},
	})

	return t.ParseGlob(glob)
}

// template returns a copy of the templates that is bound to this request.
//
// Funcs modifies the template it is called on, so binding "Data" on the shared
// templates would let concurrent requests see each other's data.
func (context *Context) template() (*template.Template, error) {
	var t *template.Template
	var err error
	if context.Site.Development {
		t, err = context.Site.parseTemplates(context.Site.TemplatesGlob)
	} else {
		t, err = context.Site.Templates.Clone()
	}
	if err != nil {
		return nil, err
	}
	return t.Funcs(template.FuncMap{"Data": func() any { return context.Data }}), nil
}

// Render renders a template.
func (context *Context) Render(name string) {
	context.saveSession()

	t, err := context.template()
	if err != nil {
		context.Site.Log.Error("failed to load templates", "error", err)
		http.Error(context.Response, "failed to load templates", http.StatusInternalServerError)
		return
	}

	if err := t.ExecuteTemplate(context.Response, name+".html", context.Data); err != nil {
		context.Site.Log.Error("failed to render template", "template", name, "error", err)
	}
}

// RenderMarkdown reads a markdown file and renders it wrapped with the markdown template.
func (context *Context) RenderMarkdown(name string) {
	data, err := os.ReadFile(filepath.Join(context.Site.TemplatesDir, name+".md"))
	if err != nil {
		context.Site.Log.Error("failed to read markdown file", "file", name, "error", err)
		context.Error("page not found", http.StatusNotFound)
		return
	}

	context.Data["Content"] = renderMarkdown(string(data))
	context.Render("markdown")
}

// violinStep defines level of detail for violin plot.
const violinStep = 0.05

// violin calculates a violin plot for given scores.
func violin(min, max float64, scores []float64) []float64 {
	var values []float64
	maxvalue := 1.0

	for p := min; p <= max; p += violinStep {
		value := 0.0
		for _, score := range scores {
			value += cubicPulse(score, 0.5, p)
		}
		if maxvalue < value {
			maxvalue = value
		}
		values = append(values, value)
	}

	maxvalue *= 1.1
	for i := range values {
		values[i] /= maxvalue
	}

	return values
}

// violinLeft creates left side path of a violin plot.
func violinLeft(min, max float64, scores []float64) string {
	points := violin(min, max, scores)
	var s strings.Builder
	s.WriteString("50,100 ")
	i := 0
	for p := min; p <= max; p += violinStep {
		s.WriteString(fmt.Sprintf("%.0f,%.0f ", 50-points[i]*50, 100-100*(p-min)/(max-min)))
		i++
	}
	s.WriteString("50,0")
	return s.String()
}

// violinRight creates right side path of a violin plot.
func violinRight(min, max float64, scores []float64) string {
	points := violin(min, max, scores)
	var s strings.Builder
	s.WriteString("50,100 ")
	i := 0
	for p := min; p <= max; p += violinStep {
		s.WriteString(fmt.Sprintf("%.0f,%.0f ", 50+points[i]*50, 100-100*(p-min)/(max-min)))
		i++
	}
	s.WriteString("50,0")
	return s.String()
}

// cubicPulse calculates a smooth distance from a value.
func cubicPulse(center, radius, at float64) float64 {
	at = at - center
	if at < 0 {
		at = -at
	}
	if at > radius {
		return 0
	}
	at /= radius
	return 1 - at*at*(3-2*at)
}

// toFloat tries to convert a to a floating point value.
func toFloat(a any) float64 {
	switch v := a.(type) {
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	}
	return 0
}
