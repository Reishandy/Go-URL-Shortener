package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/auth"
	"github.com/Reishandy/Go-URL-Shortener/internal/store"
)

type middleware func(http.Handler) http.Handler

// chain wraps h in mw so the first middleware listed runs outermost on every request.
func chain(h http.Handler, mw ...middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}

	return h
}

// statusRecorder captures the final HTT status code for request logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader records code before delegating to the underlying ResponseWriter.
func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// Write ensures impleict 200 OK writes still recorded when WriteHeader was not called.
func (sr *statusRecorder) Write(b []byte) (int, error) {
	if sr.status == 0 {
		sr.status = http.StatusOK
	}
	return sr.ResponseWriter.Write(b)
}

// Unwrap exposes the underlying writer so http.ResponseController (e.g. MaxBytesReader) works.
func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

// recoverPanic converts downstream panics into a 500 JSON response and closes the connection.
func (app *application) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Force Connection: close so net/http tears down any compromised keep-alive state.
				w.Header().Set("Connection", "close")
				app.serverError(w, r, fmt.Errorf("panic recovered: %v", rec))
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// realIP provides an IP from REMOTE_ADDR or X-Forwarded-For (rightmost).
func (app *application) realIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}

		if app.cfg.trustProxy {
			if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
				lastHeader := values[len(values)-1]
				parts := strings.Split(lastHeader, ",")
				candidate := strings.TrimSpace(parts[len(parts)-1])
				if candidate != "" {
					ip = candidate
				}
			}
		}

		next.ServeHTTP(w, withRealIP(r, ip))
	})
}

// requestIDAndLog attaches a random X-Request-ID and emits a structured request log entry.
func (app *application) requestIDAndLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := rand.Text()
		w.Header().Set("X-Request-ID", reqID)
		r = withRequestID(r, reqID)

		rec := &statusRecorder{ResponseWriter: w}
		start := time.Now()

		next.ServeHTTP(rec, r)

		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}

		app.logger.Info("http request",
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// securityHeaders sets baseline HTTP defense headers on every response.
func (app *application) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()

		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")

		next.ServeHTTP(w, r)
	})
}

// cors handles CORS headers and preflight OPTIONS responses for configured trusted origins.
func (app *application) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Tell caches that responses vary by Origin and preflight method headers.
		w.Header().Add("Vary", "Origin")
		w.Header().Add("Vary", "Access-Control-Request-Method")

		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(app.cfg.trustedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)

			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Max-Age", "300")
				w.WriteHeader(http.StatusNoContent)

				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// crossOriginProtection blocks unsafe cross-site browser request using Fetch Metadata.
func (app *application) crossOriginProtection(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()

	for _, origin := range app.cfg.trustedOrigins {
		if err := cop.AddTrustedOrigin(origin); err != nil {
			app.logger.Warn("ignoring invalid trusted origin", "origin", origin, "err", err)
		}
	}

	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.errorResponse(w, r, http.StatusForbidden, "cross-origin request blocked", nil)
	}))

	return cop.Handler(next)
}

// authenticate resolves an optional Bearer token and attaches the owning user to the request context.
func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent shared caches from serving an authenticated response to another caller.
		w.Header().Add("Vary", "Authorization")

		header := r.Header.Get("Authorization")

		// TODO: Support httpOnly
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
			app.unauthorized(w, r, "invalid or missing authentication token")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		ok, err := app.tokens.Verify(ctx, auth.HashToken(strings.TrimSpace(token)))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				app.unauthorized(w, r, "invalid or expired authentication token")
				return
			}

			app.serverError(w, r, err)
			return
		}
		if !ok {
			app.unauthorized(w, r, "invalid or expired authentication token")
			return
		}

		next.ServeHTTP(w, r)
	})
}
