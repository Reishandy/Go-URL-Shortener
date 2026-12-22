package store

import (
	"context"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/validate"
)

// Link represents a persisted shortened link.
type Link struct {
	ID            int64      `json:"id"`
	Slug          string     `json:"slug"`
	TargetURL     string     `json:"target_url"`
	Title         string     `json:"title"`
	ClickCount    int        `json:"click_count"`
	LastClickedAt *time.Time `json:"last_clicked_at"`
	Version       int        `json:"version"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// LinkStore defines the persistence contract for linkss.
type LinkStore interface {
	Click(ctx context.Context, slug string) (string, error)
	Get(ctx context.Context, id int64) (*Link, error)
	GetList(ctx context.Context) ([]Link, error)
	Create(ctx context.Context, link *Link) error
	Update(ctx context.Context, Link *Link) error
	Delete(ctx context.Context, id int64) error
}

// ValidateLink enforces domain-level constraints on link fields.
func ValidateLink(v *validate.Validator, link *Link) {
	v.Check(validate.MaxRunes(link.Title, 128), "title", "must not exceed 128 characters")

	v.Check(validate.NotBlank(link.Slug), "slug", "must be provided")
	v.Check(validate.ValidSlug(link.Slug), "slug", "must only contain alphanumeric, '-', and '_' characters")
	v.Check(validate.MaxRunes(link.Slug, 64), "slug", "must not exceed 64 characters")

	v.Check(validate.NotBlank(link.TargetURL), "target_url", "must be provided")
	v.Check(validate.ValidURL(link.TargetURL), "target_url", "must be a valid URL")
}
