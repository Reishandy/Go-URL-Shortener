package main

import "net/http"

// healthHandler handles GET /api/v1/healthz and returns service metadata as JSON.
func (app *application) healthHandler(w http.ResponseWriter, r *http.Request) {
	payload := envelope{
		"status":      "available",
		"environment": app.cfg.env,
		"version":     app.version,
	}

	if err := app.writeJSON(w, http.StatusOK, payload, nil); err != nil {
		app.serverError(w, r, err)
	}
}
