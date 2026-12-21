package main

import "net/http"

// errorResponse sends a structured JSON error payload with the given HTTP status.
func (app *application) errorResponse(w http.ResponseWriter, r *http.Request, status int, message any, headers http.Header) {
	reqID := contextRequestID(r)
	payload := envelope{
		"error":      message,
		"request_id": reqID,
	}

	if err := app.writeJSON(w, status, payload, headers); err != nil {
		app.logger.Error("failed writing error response", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// serverError logs the internal error and sends a generic 500 response without leaking details.
func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	reqID := contextRequestID(r)
	app.logger.Error("internal server error",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", reqID,
	)

	app.errorResponse(w, r, http.StatusInternalServerError, "the server encountered a problem and could not process your request", nil)
}

// badRequest sends a 400 Bad Request error response.
func (app *application) badRequest(w http.ResponseWriter, r *http.Request, message string) {
	app.errorResponse(w, r, http.StatusBadRequest, message, nil)
}

// notFound sends a 404 Not Found error response.
func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	app.errorResponse(w, r, http.StatusNotFound, "the requested resource could not be found", nil)
}

// failedValidation sends a 422 Unprocessable Entity response with per-field error messages.
func (app *application) failedValidation(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	reqID := contextRequestID(r)

	payload := envelope{
		"error":      "validation failed",
		"fields":     fields,
		"request_id": reqID,
	}
	if err := app.writeJSON(w, http.StatusUnprocessableEntity, payload, nil); err != nil {
		app.logger.Error("failed writing validation response", "err", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// unsupportedMediaType sends a 415 Unsupported Media Type error response.
func (app *application) unsupportedMediaType(w http.ResponseWriter, r *http.Request, message string) {
	app.errorResponse(w, r, http.StatusUnsupportedMediaType, message, nil)
}

// payloadTooLarge sends a 413 Payload Too Large error response.
func (app *application) payloadTooLarge(w http.ResponseWriter, r *http.Request, message string) {
	app.errorResponse(w, r, http.StatusRequestEntityTooLarge, message, nil)
}

// rateLimitExceeded sends a 429 Too Many Requests error response.
func (app *application) rateLimitExceeded(w http.ResponseWriter, r *http.Request) {
	app.errorResponse(w, r, http.StatusTooManyRequests, "rate limit exceeded", nil)
}

// conflict sends a 409 Conflict error response.
func (app *application) conflict(w http.ResponseWriter, r *http.Request, message string) {
	app.errorResponse(w, r, http.StatusConflict, message, nil)
}

// unauthorized sends a 401 response with the RFC 6750 Bearer challenge header.
func (app *application) unauthorized(w http.ResponseWriter, r *http.Request, message string) {
	headers := http.Header{"WWW-Authenticate": []string{"Bearer"}}
	app.errorResponse(w, r, http.StatusUnauthorized, message, headers)
}

// forbidden sends a 403 Forbidden error response.
func (app *application) forbidden(w http.ResponseWriter, r *http.Request) {
	app.errorResponse(w, r, http.StatusForbidden, "you do not have permission to access this resource", nil)
}
