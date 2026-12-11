// Package repository is the data-access layer: the only package that talks
// to MongoDB collections. Handlers depend on small interfaces (see
// handlers/stores.go) that these types satisfy, so tests can use fakes.
package repository

import "errors"

var (
	// ErrNotFound is returned when a lookup matches no document.
	ErrNotFound = errors.New("not found")
	// ErrDuplicate is returned when a unique index rejects an insert.
	ErrDuplicate = errors.New("duplicate")
)
