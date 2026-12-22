package store

import "errors"

var (
	// ErrNotFound indicates a requested record does not exists in storage.
	ErrNotFound = errors.New("record not found")

	// ErrEditConflict indicates an optimistic locking version mismatch on update.
	ErrEditConflict = errors.New("edit conflict")

	// ErrSlugTaken indicates a slug is already taken.
	ErrSlugTaken = errors.New("slug taken")
)
