package eventstore

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"
)

func (s *Store) Rebuild(ctx context.Context) error {
	return s.Transact(ctx, func(tx *sql.Tx) error {
		if err := s.projector.Reset(ctx, tx); err != nil {
			return fmt.Errorf("reset projections: %w", err)
		}
		events, err := listEvents(ctx, tx)
		if err != nil {
			return err
		}
		for _, event := range events {
			if err := s.projector.Apply(ctx, tx, event); err != nil {
				return fmt.Errorf("replay seq %d (%s): %w", event.Seq, event.EventType, err)
			}
		}
		lastSeq := int64(0)
		if len(events) > 0 {
			lastSeq = events[len(events)-1].Seq
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO projection_meta(key, value, updated_at) VALUES ('last_seq', ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			fmt.Sprintf("%d", lastSeq), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

func (s *Store) Verify(ctx context.Context) (int, error) {
	events, err := listEvents(ctx, s.db)
	if err != nil {
		return 0, err
	}
	expectedPrev := GenesisHash()
	for index, event := range events {
		if event.Seq != int64(index+1) {
			return 0, fmt.Errorf("event sequence gap at seq %d", event.Seq)
		}
		if event.PrevHash != expectedPrev {
			return 0, fmt.Errorf("hash chain broken at seq %d", event.Seq)
		}
		if event.Hash() != event.EventHash {
			return 0, fmt.Errorf("event hash mismatch at seq %d", event.Seq)
		}
		expectedPrev = event.EventHash
	}
	return len(events), nil
}

func (s *Store) Backup(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("backup target already exists: %s", path)
	}
	quoted := "'" + strings.ReplaceAll(path, "'", "''") + "'"
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO "+quoted); err != nil {
		return fmt.Errorf("backup database: %w", err)
	}
	return nil
}
