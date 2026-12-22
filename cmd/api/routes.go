package main

import "net/http"

// routes registers public, authenticated, and admin endpoints behind the middleware chain.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/healthz", app.healthHandler)

	mux.HandleFunc("GET /api/v1/links", app.listLinkHandler)
	mux.HandleFunc("GET /api/v1/links/{id}", app.getLinkHandler)
	mux.HandleFunc("POST /api/v1/links", app.createLinkHandler)
	mux.HandleFunc("PATCH /api/v1/links/{id}", app.updateLinkHandler)
	mux.HandleFunc("DELETE /api/v1/links/{id}", app.deleteLinkHandler)

	mux.HandleFunc("GET /{slug}", app.clickLinkHandler)

	// TODO: Replace with render not found
	mux.HandleFunc("/", app.notFound)

	// TODO: Auth
	return chain(
		mux,
		app.recoverPanic,
		app.realIP,
		app.requestIDAndLog,
		app.securityHeaders,
		app.cors,
		app.crossOriginProtection,
		app.rateLimit,
	)
}
