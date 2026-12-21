package main

import "net/http"

// routes registers public, authenticated, and admin endpoints behind the middleware chain.
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/healthz", app.healthHandler)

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
