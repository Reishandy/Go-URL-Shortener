package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Reishandy/Go-URL-Shortener/internal/store"
)

// TokenStore implements store.TokenStore using SQLite.
type TokenStore struct {
	db *sql.DB
}

// NewTokenStore returns a SQLite-backed TokenStore.
func NewTokenStore(db *sql.DB) *TokenStore {
	return &TokenStore{db: db}
}

// Create prunes expired tokens and stores a hashed bearer token with its UTC expiration.
func (s *TokenStore) Create(ctx context.Context, token store.Token) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM tokens WHERE expires_at <= ?`, now); err != nil {
		return err
	}

	const query = `
            INSERT INTO tokens (hash, expires_at)
            VALUES (?, ?)`

	_, err := s.db.ExecContext(ctx, query,
		token.Hash,
		token.ExpiresAt.UTC().Format(time.RFC3339),
	)
	return err
}

// Verify reports whether a hashed bearer token exists and has not expired.
func (s *TokenStore) Verify(ctx context.Context, hash []byte) (bool, error) {
	const query = `
            SELECT 1
            FROM tokens
            WHERE hash = ? AND expires_at > ?`

	now := time.Now().UTC().Format(time.RFC3339)

	var exists int
	err := s.db.QueryRowContext(ctx, query, hash, now).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

// DeleteByHash revokes a single session token by its SHA-256 digest.
func (s *TokenStore) DeleteByHash(ctx context.Context, hash []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM tokens WHERE hash = ?`, hash)
	return err
}
