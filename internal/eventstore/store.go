package eventstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Store struct {
	db        *sql.DB
	projector Projector
}

func NewStore(db *sql.DB, projector Projector) *Store {
	return &Store{db: db, projector: projector}
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) Transact(ctx context.Context, fn func(*sql.Tx) error) error {
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			lastErr = err
			if isBusyError(err) && attempt < 3 {
				time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
				continue
			}
			return err
		}
		if err := fn(tx); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			lastErr = err
			if isBusyError(err) && attempt < 3 {
				time.Sleep(time.Duration(attempt+1) * 25 * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return fmt.Errorf("transaction retry exhausted: %w", lastErr)
}

func (s *Store) Append(ctx context.Context, req AppendRequest) (Event, bool, error) {
	var event Event
	var replayed bool
	err := s.Transact(ctx, func(tx *sql.Tx) error {
		var err error
		event, replayed, err = s.AppendTx(ctx, tx, req)
		return err
	})
	if err != nil {
		return Event{}, false, err
	}
	return event, replayed, nil
}

func isBusyError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "sqlite_busy") || strings.Contains(message, "sqlite_locked") || errors.Is(err, sql.ErrConnDone)
}
