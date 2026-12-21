package main

import (
	"context"
	"net/http"
)

// contextKey is unexported so context keys cannot collide with other packages.
type contextKey string

const (
	requestIDContextKey contextKey = "request_id"
	realIPContextKey    contextKey = "real_ip"
)

// withRequestID returns a shallow copy of r carrying the generated request ID.
func withRequestID(r *http.Request, id string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), requestIDContextKey, id))
}

// contextRequestID extracts the request ID attached by requestIDAndLog, or "" if absent.
func contextRequestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDContextKey).(string)
	return id
}

// withRealIP returns a shallow copy of r carrying caller's real IP.
func withRealIP(r *http.Request, ip string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), realIPContextKey, ip))
}

// contextRealIP extracts the caller's real IP attached by realIP, or "" if absent.
func contextRealIP(r *http.Request) string {
	ip, _ := r.Context().Value(realIPContextKey).(string)
	return ip
}

// TODO: withUser
