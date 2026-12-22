package store

import (
	"context"
	"time"
)

// Token represents a hashed bearer session token stored in the database.
type Token struct {
	Hash      []byte
	ExpiresAt time.Time
}

// TokenStore defines the persistence contract for bearer session tokens.
type TokenStore interface {
	Create(ctx context.Context, token Token) error
	Verify(ctx context.Context, hash []byte) (bool, error)
	DeleteByHash(ctx context.Context, hash []byte) error
}
