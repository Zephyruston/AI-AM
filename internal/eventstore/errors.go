package eventstore

import "errors"

var (
	ErrVersionConflict = errors.New("aggregate version conflict")
	ErrIdempotency     = errors.New("idempotency key reused with a different request")
	ErrNotFound        = errors.New("event not found")
	ErrInvalidEvent    = errors.New("invalid event")
)
