package main

import "net/http"

// homeHandler handles GET / and renders the home page.
func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "home.tmpl.html", nil)
}
