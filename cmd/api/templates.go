package main

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"

	"github.com/Reishandy/Go-URL-Shortener/ui"
)

// newTemplateCache parses every page template alongside base.tmpl.html once at startup.
// Each page gets its own *template.Template so per-page "title" and "main" definitions
// do not overwrite one another. path.Base is used because io/fs paths always use '/'.
func newTemplateCache() (map[string]*template.Template, error) {
	cache := make(map[string]*template.Template)

	pages, err := fs.Glob(ui.Files, "html/pages/*.tmpl.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := path.Base(page)

		ts, err := template.ParseFS(ui.Files, "html/base.tmpl.html", page)
		if err != nil {
			return nil, fmt.Errorf("parse template %q: %w", page, err)
		}

		cache[name] = ts
	}

	return cache, nil
}

// render executes the named page template within the shared base layout and writes it as HTML.
// Rendering into a buffer first ensures template errors can still return a clean 500 response.
func (app *application) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	ts, ok := app.templates[page]
	if !ok {
		app.serverError(w, r, fmt.Errorf("template %q does not exist", page))
		return
	}

	var buf bytes.Buffer
	if err := ts.ExecuteTemplate(&buf, "base", data); err != nil {
		app.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if _, err := buf.WriteTo(w); err != nil {
		app.logger.Error("failed writing HTML response", "err", err)
	}
}

// renderNotFound writes the HTML 404 page.
func (app *application) renderNotFound(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusNotFound, "not_found.tmpl.html", nil)
}
