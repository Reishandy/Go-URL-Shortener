package main

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
)

// maxBodyBytes bounds incoming JSON request bodies to prevent memory exhaustion.
const maxBodyBytes = 1 << 20 // 1MiB

// envelope wraps top-level JSON response objects for consistent API payloads.
type envelope map[string]any

var (
	errUnsupportedMediaType = errors.New("Content-Type must be application/json")
	errPayloadTooLarge      = errors.New("request body too large")
)

// writeJSON encodes data as JSON, applies optional headers, and writes status.
func (app *application) writeJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {
	var opts []json.Options
	if app.cfg.env == "development" {
		opts = append(opts, jsontext.WithIndent("  "))
	}

	// Marshal into a buffer first so wncoding errors never leave a partial 200 response on the wire.
	var buf bytes.Buffer
	if err := json.MarshalWrite(&buf, data, opts...); err != nil {
		return err
	}
	buf.WriteByte('\n')

	maps.Copy(w.Header(), headers)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err := w.Write(buf.Bytes())
	return err
}

// readJSON enforces application/json, bounds body size, and decodes strictly into dst.
func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	ct := r.Header.Get("Content-Type")
	if ct != "" {
		mediaType, _, err := mime.ParseMediaType(ct)
		if err != nil || mediaType != "application/json" {
			return errUnsupportedMediaType
		}
	} else {
		return errUnsupportedMediaType
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	// Reject unknown fields so client typos or mass-assignment attmepts fail loudly.
	err := json.UnmarshalRead(r.Body, dst, json.RejectUnknownMembers(true))
	if err == nil {
		return nil
	}

	if maxErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return fmt.Errorf("%w: body must not be larger than %d bytes", errPayloadTooLarge, maxErr.Limit)
	}

	if errors.Is(err, io.EOF) {
		return errors.New("body must not be empty")
	}

	if synErr, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		if errors.Is(synErr.Err, io.EOF) || errors.Is(synErr.Err, io.ErrUnexpectedEOF) {
			return errors.New("body must not be empty or truncated")
		}
		return fmt.Errorf("body contains badly-formed JSON (at byte %d)", synErr.ByteOffset)
	}

	if semErr, ok := errors.AsType[*json.SemanticError](err); ok {
		if errors.Is(semErr.Err, json.ErrUnknownName) {
			return fmt.Errorf("body contains unknown key %q", semErr.JSONPointer.LastToken())
		}

		if semErr.JSONPointer != "" {
			return fmt.Errorf("body contains incorrect JSON type for field %q", semErr.JSONPointer.LastToken())
		}

		return errors.New("body contains incorrect JSON type")
	}

	return err
}

// readRequestJSON decodes the request body into dst and writes the appropriate 4xx error on failure.
func (app *application) readRequestJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	err := app.readJSON(w, r, dst)
	if err == nil {
		return true
	}

	switch {
	case errors.Is(err, errUnsupportedMediaType):
		app.unsupportedMediaType(w, r, err.Error())
	case errors.Is(err, errPayloadTooLarge):
		app.payloadTooLarge(w, r, err.Error())
	default:
		app.badRequest(w, r, err.Error())
	}
	return false
}
