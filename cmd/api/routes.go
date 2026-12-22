package main

import "net/http"

// routes registers public, authenticated, and admin endpoints behind the middleware chain.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/healthz", app.healthHandler)

	mux.HandleFunc("POST /api/v1/auth/login", app.loginHandler)
	mux.Handle("POST /api/v1/auth/logout", app.authenticate(http.HandlerFunc(app.logoutHandler)))

	mux.Handle("GET /api/v1/links", app.authenticate(http.HandlerFunc(app.listLinkHandler)))
	mux.Handle("GET /api/v1/links/{id}", app.authenticate(http.HandlerFunc(app.getLinkHandler)))
	mux.Handle("POST /api/v1/links", app.authenticate(http.HandlerFunc(app.createLinkHandler)))
	mux.Handle("PATCH /api/v1/links/{id}", app.authenticate(http.HandlerFunc(app.updateLinkHandler)))
	mux.Handle("DELETE /api/v1/links/{id}", app.authenticate(http.HandlerFunc(app.deleteLinkHandler)))

	mux.HandleFunc("GET /{slug}", app.clickLinkHandler)

	// TODO: Replace with render not found
	mux.HandleFunc("/", app.notFound)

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
