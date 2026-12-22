package main

import (
	"context"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/Reishandy/Go-URL-Shortener/ui"
)

var staticFileServer = http.FileServerFS(ui.Files)

type homePageData struct {
	Authenticated bool
}

// homeHandler handles GET /, checking any existing session cookie so authenticated
// users land straight on the dashboard without a login flash.
func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	authenticated := false

	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if token := strings.TrimSpace(cookie.Value); token != "" {
			ctx, cancel := context.WithTimeout(r.Context(), handlerTimeoutSecond)
			defer cancel()

			valid, err := app.verifySessionToken(ctx, token)
			if err != nil {
				app.serverError(w, r, err)
				return
			}
			if valid {
				authenticated = true
			} else {
				app.clearSessionCookie(w)
			}
		}
	}

	app.render(w, r, http.StatusOK, "home.tmpl.html", homePageData{
		Authenticated: authenticated,
	})
}

// staticHandler serves embedded files under /static/ without exposing directory listings.
func (app *application) staticHandler(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/") {
		app.renderNotFound(w, r)
		return
	}

	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if !strings.HasPrefix(name, "static/") {
		app.renderNotFound(w, r)
		return
	}

	info, err := fs.Stat(ui.Files, name)
	if err != nil || info.IsDir() {
		app.renderNotFound(w, r)
		return
	}

	if app.cfg.env == "development" {
		w.Header().Set("Cache-Control", "no-cache")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}

	staticFileServer.ServeHTTP(w, r)
}
