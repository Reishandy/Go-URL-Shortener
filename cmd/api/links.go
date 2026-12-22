package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/store"
	"github.com/Reishandy/Go-URL-Shortener/internal/validate"
)

const timeoutSecond = 3 * time.Second

// clickLinkHandler handles GET /{slug}.
func (app *application) clickLinkHandler(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	targetURL, err := app.links.Click(ctx, slug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			// TODO: Replace with render not found
			app.notFound(w, r)
			return
		}

		app.serverError(w, r, err)
		return
	}

	w.Header().Set("Location", targetURL)
	w.WriteHeader(http.StatusFound)
}

// getLinkHandler handles GET /api/v1/links/{id}.
func (app *application) getLinkHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r)
	if !ok {
		app.notFound(w, r)
	}

	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	link, err := app.links.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFound(w, r)
			return
		}

		app.serverError(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{"link": link}, nil); err != nil {
		app.serverError(w, r, err)
	}
}

// listLinkHandler handles GET /api/v1/links.
func (app *application) listLinkHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	links, err := app.links.GetList(ctx)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{"links": links}, nil); err != nil {
		app.serverError(w, r, err)
	}
}

// createLinkHandler handles POST /api/v1/links.
func (app *application) createLinkHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Slug      string `json:"slug"`
		TargetURL string `json:"target_url"`
		Title     string `json:"title"`
	}
	if !app.readRequestJSON(w, r, &input) {
		return
	}

	// TODO: Check if actually works
	if input.Slug == "api" {
		app.conflict(w, r, "slug taken")
		return
	}

	link := &store.Link{
		Slug:      strings.TrimSpace(input.Slug),
		TargetURL: strings.TrimSpace(input.TargetURL),
		Title:     strings.TrimSpace(input.Title),
	}

	v := validate.New()
	store.ValidateLink(v, link)
	if !v.Valid() {
		app.failedValidation(w, r, v.Errors)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	if err := app.links.Create(ctx, link); err != nil {
		if errors.Is(err, store.ErrSlugTaken) {
			app.conflict(w, r, "slug taken")
			return
		}

		app.serverError(w, r, err)
		return
	}

	headers := http.Header{
		"Location": []string{fmt.Sprintf("/v1/links/%d", link.ID)},
	}
	if err := app.writeJSON(w, http.StatusCreated, envelope{"link": link}, headers); err != nil {
		app.serverError(w, r, err)
	}
}

// updateLinkHandler handles PATCH /api/v1/links/{id}.
func (app *application) updateLinkHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r)
	if !ok {
		app.notFound(w, r)
		return
	}

	// Use pointers so omitted JSON fields are distinguishable from explicit false or "".
	var input struct {
		Slug      *string `json:"slug"`
		TargetURL *string `json:"target_url"`
		Title     *string `json:"title"`
		Version   *int    `json:"version"`
	}
	if !app.readRequestJSON(w, r, &input) {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	link, err := app.links.Get(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFound(w, r)
			return
		}

		app.serverError(w, r, err)
		return
	}

	if input.Slug != nil {
		link.Slug = strings.TrimSpace(*input.Slug)
	}
	if input.TargetURL != nil {
		link.TargetURL = strings.TrimSpace(*input.TargetURL)
	}
	if input.Title != nil {
		link.Title = strings.TrimSpace(*input.Title)
	}

	v := validate.New()
	store.ValidateLink(v, link)
	if input.Version != nil {
		v.Check(*input.Version > 0, "version", "must be a positive integer")
	}
	if !v.Valid() {
		app.failedValidation(w, r, v.Errors)
		return
	}

	if input.Version != nil && *input.Version != link.Version {
		app.conflict(w, r, "unable to update the record due to an edit conflict, please try again")
		return
	}

	if err := app.links.Update(ctx, link); err != nil {
		if errors.Is(err, store.ErrEditConflict) {
			app.conflict(w, r, "unable to update the record due to an edit conflict, please try again")
			return
		}

		if errors.Is(err, store.ErrSlugTaken) {
			app.conflict(w, r, "slug taken")
			return
		}

		app.serverError(w, r, err)
		return
	}

	if err := app.writeJSON(w, http.StatusOK, envelope{"link": link}, nil); err != nil {
		app.serverError(w, r, err)
	}
}

// deleteLinkHandler handles DELETE /api/v1/links/{id}.
func (app *application) deleteLinkHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r)
	if !ok {
		app.notFound(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), timeoutSecond)
	defer cancel()

	if err := app.links.Delete(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			app.notFound(w, r)
			return
		}

		app.serverError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// parseIDParam parses a positive integer {id} path parameter.
func parseIDParam(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}

	return id, true
}
