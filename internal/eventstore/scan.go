package eventstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (Event, error) {
	var event Event
	var actor sql.NullString
	var occurredAt, recordedAt string
	var payload []byte
	if err := row.Scan(&event.Seq, &event.EventID, &event.AggregateType, &event.AggregateID, &event.AggregateVersion, &event.EventType, &actor, &occurredAt, &recordedAt, &event.RequestID, &payload, &event.PrevHash, &event.EventHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, err
	}
	if actor.Valid {
		value := actor.String
		event.ActorUserID = &value
	}
	var err error
	event.OccurredAt, err = time.Parse(time.RFC3339Nano, occurredAt)
	if err != nil {
		return Event{}, fmt.Errorf("parse occurred_at: %w", err)
	}
	event.RecordedAt, err = time.Parse(time.RFC3339Nano, recordedAt)
	if err != nil {
		return Event{}, fmt.Errorf("parse recorded_at: %w", err)
	}
	event.Payload = json.RawMessage(payload)
	return event, nil
}

func listEvents(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) ([]Event, error) {
	rows, err := db.QueryContext(ctx, `SELECT seq, event_id, aggregate_type, aggregate_id, aggregate_version, event_type, actor_user_id, occurred_at, recorded_at, request_id, payload_json, prev_hash, event_hash FROM domain_events ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []Event
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
