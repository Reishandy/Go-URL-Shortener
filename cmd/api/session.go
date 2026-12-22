package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/auth"
	"github.com/Reishandy/Go-URL-Shortener/internal/store"
)

// sessionCookieName is the HttpOnly cookie carrying the browser session token.
const sessionCookieName = "session_token"

// extractRequestToken reads a token from the Authorization Bearer header,
// falling back to the HttpOnly session cookie when no header is present.
func extractRequestToken(r *http.Request) (string, bool) {
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			return "", false
		}
		token = strings.TrimSpace(token)
		return token, token != ""
	}

	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}

	token := strings.TrimSpace(cookie.Value)
	return token, token != ""
}

// verifySessionToken hashes token and checks whether an active matching token exists.
func (app *application) verifySessionToken(ctx context.Context, token string) (bool, error) {
	ok, err := app.tokens.Verify(ctx, auth.HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	return ok, err
}

// setSessionCookie stores the session token in an HttpOnly cookie for browser clients.
func (app *application) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(app.cfg.tokenExpiryHours.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   app.cfg.env == "production",
	})
}

// clearSessionCookie expires the browser session cookie.
func (app *application) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   app.cfg.env == "production",
	})
}
