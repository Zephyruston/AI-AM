package eventstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"aiam/internal/platform/database"
	"aiam/internal/platform/migrations"
)

type testProjector struct{}

func (testProjector) Reset(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM test_projection`)
	return err
}

func (testProjector) Apply(ctx context.Context, tx *sql.Tx, event Event) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO test_projection(event_id, event_type, payload) VALUES (?, ?, ?)`, event.EventID, event.EventType, string(event.Payload))
	return err
}

func setupStore(t *testing.T) *Store {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE test_projection (event_id TEXT PRIMARY KEY, event_type TEXT NOT NULL, payload TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	return NewStore(db, testProjector{})
}

func TestAppendVerifyAndRebuild(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()
	first, replayed, err := store.Append(ctx, AppendRequest{AggregateType: "test", AggregateID: "1", EventType: "Created", IdempotencyKey: "one", Payload: map[string]any{"name": "first"}})
	if err != nil || replayed {
		t.Fatalf("append first: replayed=%v err=%v", replayed, err)
	}
	second, _, err := store.Append(ctx, AppendRequest{AggregateType: "test", AggregateID: "1", EventType: "Updated", ExpectedVersion: 1, IdempotencyKey: "two", Payload: map[string]any{"name": "second"}})
	if err != nil {
		t.Fatal(err)
	}
	if second.PrevHash != first.EventHash {
		t.Fatal("hash chain did not link events")
	}
	if count, err := store.Verify(ctx); err != nil || count != 2 {
		t.Fatalf("verify count=%d err=%v", count, err)
	}
	if _, err := store.DB().Exec(`DELETE FROM test_projection`); err != nil {
		t.Fatal(err)
	}
	if err := store.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := store.DB().QueryRow(`SELECT COUNT(*) FROM test_projection`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("rebuild count=%d err=%v", count, err)
	}
}

func TestVersionConflictAndIdempotency(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()
	req := AppendRequest{AggregateType: "test", AggregateID: "1", EventType: "Created", IdempotencyKey: "same", Payload: map[string]any{"value": 1}}
	if _, _, err := store.Append(ctx, req); err != nil {
		t.Fatal(err)
	}
	if _, replayed, err := store.Append(ctx, req); err != nil || !replayed {
		t.Fatalf("idempotent replay=%v err=%v", replayed, err)
	}
	req.Payload = map[string]any{"value": 2}
	if _, _, err := store.Append(ctx, req); !errors.Is(err, ErrIdempotency) {
		t.Fatalf("expected idempotency error, got %v", err)
	}
	req.IdempotencyKey = "new"
	req.ExpectedVersion = 0
	if _, _, err := store.Append(ctx, req); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected version conflict, got %v", err)
	}
}

func TestVerifyDetectsTampering(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()
	if _, _, err := store.Append(ctx, AppendRequest{AggregateType: "test", AggregateID: "1", EventType: "Created", IdempotencyKey: "one", Payload: map[string]any{"name": "original"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`DROP TRIGGER domain_events_no_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`UPDATE domain_events SET payload_json = '{"name":"tampered"}'`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Verify(ctx); err == nil {
		t.Fatal("expected hash verification to detect tampering")
	}
}

func TestAppendOnlyAndBackup(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()
	if _, _, err := store.Append(ctx, AppendRequest{AggregateType: "test", AggregateID: "1", EventType: "Created", IdempotencyKey: "one", Payload: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`UPDATE domain_events SET event_type = 'Changed'`); err == nil {
		t.Fatal("expected update trigger to reject mutation")
	}
	if _, err := store.DB().Exec(`DELETE FROM domain_events`); err == nil {
		t.Fatal("expected delete trigger to reject mutation")
	}
	backup := filepath.Join(t.TempDir(), "backup.db")
	if err := store.Backup(ctx, backup); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Verify(ctx); err != nil {
		t.Fatal(fmt.Errorf("verify after backup: %w", err))
	}
}
