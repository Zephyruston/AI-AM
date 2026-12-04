package eventstore

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) HasIdempotencyKey(ctx context.Context, key string) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM idempotency_keys WHERE idempotency_key = ?`, key).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return exists > 0, err
}
