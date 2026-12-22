package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/store"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// LinkStore implements store.LinkStore using SQLite.
type LinkStore struct {
	db *sql.DB
}

// NewLinkStore returns a SQLite-backed LinkStore.
func NewLinkStore(db *sql.DB) *LinkStore {
	return &LinkStore{db: db}
}

// Click returns target url from a slug, updating its last clicked at and click count
// and returning store.ErrNotFound if none exists.
func (s *LinkStore) Click(ctx context.Context, slug string) (string, error) {
	now := time.Now().UTC().Truncate(time.Second)
	nowStr := now.Format(time.RFC3339)

	const query = `
		UPDATE links
		SET click_count = click_count + 1, last_clicked_at = ?
		WHERE slug = ?
		RETURNING target_url;`

	var targetUrl string

	err := s.db.QueryRowContext(ctx, query,
		nowStr,
		slug,
	).Scan(&targetUrl)
	if errors.Is(err, sql.ErrNoRows) {
		return "", store.ErrNotFound
	}
	if err != nil {
		return "", err
	}

	return targetUrl, nil
}

// Get returns a single link by ID, returning store.ErrNotFound if none exists.
func (s *LinkStore) Get(ctx context.Context, id int64) (*store.Link, error) {
	const query = `
		SELECT id, slug, target_url, title, click_count, last_clicked_at, version, created_at, updated_at
		FROM links
		WHERE id = ?`

	var (
		l              store.Link
		lastClickedStr sql.NullString
		createdStr     string
		updatedStr     string
	)

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&l.ID,
		&l.Slug,
		&l.TargetURL,
		&l.Title,
		&l.ClickCount,
		&lastClickedStr,
		&l.Version,
		&createdStr,
		&updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if lastClickedStr.Valid {
		t, err := time.Parse(time.RFC3339, lastClickedStr.String)
		if err != nil {
			return nil, err
		}

		l.LastClickedAt = &t
	}
	if l.CreatedAt, err = time.Parse(time.RFC3339, createdStr); err != nil {
		return nil, err
	}
	if l.UpdatedAt, err = time.Parse(time.RFC3339, updatedStr); err != nil {
		return nil, err
	}

	return &l, nil
}

// GetList returns all links ordered by newest date created.
func (s *LinkStore) GetList(ctx context.Context) ([]store.Link, error) {
	const query = `
		SELECT id, slug, target_url, title, click_count, last_clicked_at, version, created_at, updated_at
		FROM links
		ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := []store.Link{}
	for rows.Next() {
		var (
			l              store.Link
			lastClickedStr sql.NullString
			createdStr     string
			updatedStr     string
		)

		if err := rows.Scan(
			&l.ID,
			&l.Slug,
			&l.TargetURL,
			&l.Title,
			&l.ClickCount,
			&lastClickedStr,
			&l.Version,
			&createdStr,
			&updatedStr,
		); err != nil {
			return nil, err
		}

		if lastClickedStr.Valid {
			t, err := time.Parse(time.RFC3339, lastClickedStr.String)
			if err != nil {
				return nil, err
			}

			l.LastClickedAt = &t
		}
		if l.CreatedAt, err = time.Parse(time.RFC3339, createdStr); err != nil {
			return nil, err
		}
		if l.UpdatedAt, err = time.Parse(time.RFC3339, updatedStr); err != nil {
			return nil, err
		}

		links = append(links, l)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

// Create inserts a new link and populates its generated ID, version and timestamps.
func (s *LinkStore) Create(ctx context.Context, link *store.Link) error {
	now := time.Now().UTC().Truncate(time.Second)
	nowStr := now.Format(time.RFC3339)

	const query = `
		INSERT INTO links (slug, target_url, title, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, version`

	err := s.db.QueryRowContext(ctx, query,
		link.Slug,
		link.TargetURL,
		link.Title,
		nowStr,
		nowStr,
	).Scan(&link.ID, &link.Version)
	if err != nil {
		if isUniqueConstraint(err) {
			return store.ErrSlugTaken
		}

		return err
	}

	link.ClickCount = 0
	link.LastClickedAt = nil
	link.CreatedAt = now
	link.UpdatedAt = now

	return nil
}

// Update saves link changes using optimistic locking on Version, returning store.ErrEditConflict on mismatch.
func (s *LinkStore) Update(ctx context.Context, link *store.Link) error {
	now := time.Now().UTC().Truncate(time.Second)
	nowStr := now.Format(time.RFC3339)

	const query = `
		UPDATE links
		SET slug = ?, target_url = ?, title = ?, version = version + 1, updated_at = ?
		WHERE id = ? AND version = ?
		returning version`

	err := s.db.QueryRowContext(ctx, query,
		link.Slug,
		link.TargetURL,
		link.Title,
		nowStr,
		link.ID,
		link.Version,
	).Scan(&link.Version)
	if err != nil {
		if isUniqueConstraint(err) {
			return store.ErrSlugTaken
		}
		if errors.Is(err, sql.ErrNoRows) {
			return store.ErrEditConflict
		}

		return err
	}

	link.UpdatedAt = now
	return nil
}

// Delete removes a link by ID, returning store.ErrNotFound if no row was deleted.
func (s *LinkStore) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM links WHERE id = ?`, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return store.ErrNotFound
	}

	return nil
}

// isUniqueConstraint helps identify UNIQUE constraint error.
func isUniqueConstraint(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
