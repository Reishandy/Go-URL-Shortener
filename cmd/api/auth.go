package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/auth"
	"github.com/Reishandy/Go-URL-Shortener/internal/store"
	"github.com/Reishandy/Go-URL-Shortener/internal/validate"
)

// loginHandler handles POST /api/v1/auth/login, verifying password and minting a 24h bearer token.
func (app *application) loginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password string `json:"password"`
	}
	if !app.readRequestJSON(w, r, &input) {
		return
	}

	v := validate.New()
	v.Check(validate.NotBlank(input.Password), "password", "must be provided")
	if !v.Valid() {
		app.failedValidation(w, r, v.Errors)
		return
	}

	inputHash := sha256.Sum256([]byte(input.Password))
	expectedHash := sha256.Sum256([]byte(app.cfg.adminPassword))
	ok := subtle.ConstantTimeCompare(inputHash[:], expectedHash[:]) == 1
	if !ok {
		app.unauthorized(w, r, "invalid authentication password")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), handlerTimeoutSecond)
	defer cancel()

	plaintext, hash := auth.GenerateToken()
	expiresAt := time.Now().UTC().Add(app.cfg.tokenExpiryHours)

	if err := app.tokens.Create(ctx, store.Token{
		Hash:      hash,
		ExpiresAt: expiresAt,
	}); err != nil {
		app.serverError(w, r, err)
	}

	payload := envelope{
		"token":      plaintext,
		"expires_at": expiresAt,
	}
	if err := app.writeJSON(w, http.StatusOK, payload, nil); err != nil {
		app.serverError(w, r, err)
	}
}

// logoutHandler handles POST /apu/v1/auth/logout, revoking the caller's current bearer token.
func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Check httpOnly
	_, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")

	ctx, cancel := context.WithTimeout(r.Context(), handlerTimeoutSecond)
	defer cancel()

	if err := app.tokens.DeleteByHash(ctx, auth.HashToken(strings.TrimSpace(token))); err != nil {
		app.serverError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
