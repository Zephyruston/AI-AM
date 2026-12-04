package eventstore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type AppendRequest struct {
	AggregateType   string
	AggregateID     string
	EventType       string
	ExpectedVersion int
	ActorUserID     *string
	IdempotencyKey  string
	Payload         any
	OccurredAt      time.Time
	AfterApply      func(context.Context, *sql.Tx, Event) error
}

func (s *Store) AppendTx(ctx context.Context, tx *sql.Tx, req AppendRequest) (Event, bool, error) {
	if req.AggregateType == "" || req.AggregateID == "" || req.EventType == "" {
		return Event{}, false, ErrInvalidEvent
	}
	if req.IdempotencyKey == "" {
		return Event{}, false, fmt.Errorf("%w: idempotency key is required", ErrInvalidEvent)
	}
	payload, err := json.Marshal(req.Payload)
	if err != nil {
		return Event{}, false, fmt.Errorf("marshal payload: %w", err)
	}
	if string(payload) == "null" {
		payload = []byte("{}")
	}
	requestHash := requestFingerprint(req, payload)
	if req.IdempotencyKey != "" {
		event, replayed, err := s.replayIdempotency(ctx, tx, req, requestHash)
		if err != nil || replayed {
			return event, replayed, err
		}
	}

	var currentVersion int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(aggregate_version), 0) FROM domain_events WHERE aggregate_type = ? AND aggregate_id = ?`, req.AggregateType, req.AggregateID).Scan(&currentVersion); err != nil {
		return Event{}, false, err
	}
	if currentVersion != req.ExpectedVersion {
		return Event{}, false, fmt.Errorf("%w: expected %d, current %d", ErrVersionConflict, req.ExpectedVersion, currentVersion)
	}

	var nextSeq int64
	var prevHash string
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) + 1, COALESCE((SELECT event_hash FROM domain_events ORDER BY seq DESC LIMIT 1), ?) FROM domain_events`, GenesisHash()).Scan(&nextSeq, &prevHash); err != nil {
		return Event{}, false, err
	}
	requestID := RequestIDFromContext(ctx)
	if requestID == "" {
		requestID = newUUID()
	}
	occurredAt := req.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	event := NewEvent(nextSeq, req.AggregateType, req.AggregateID, req.EventType, currentVersion+1, req.ActorUserID, occurredAt, requestID, payload, prevHash)
	if _, err := tx.ExecContext(ctx, `INSERT INTO domain_events
		(seq, event_id, aggregate_type, aggregate_id, aggregate_version, event_type, actor_user_id, occurred_at, recorded_at, request_id, payload_json, prev_hash, event_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.Seq, event.EventID, event.AggregateType, event.AggregateID, event.AggregateVersion, event.EventType,
		nullableString(event.ActorUserID), event.OccurredAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano),
		event.RequestID, string(event.Payload), event.PrevHash, event.EventHash); err != nil {
		return Event{}, false, err
	}
	if err := s.projector.Apply(ctx, tx, event); err != nil {
		return Event{}, false, fmt.Errorf("project %s: %w", event.EventType, err)
	}
	if req.AfterApply != nil {
		if err := req.AfterApply(ctx, tx, event); err != nil {
			return Event{}, false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO idempotency_keys(idempotency_key, actor_user_id, request_hash, event_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		req.IdempotencyKey, nullableString(req.ActorUserID), requestHash, event.EventID, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return Event{}, false, err
	}
	return event, false, nil
}

func (s *Store) replayIdempotency(ctx context.Context, tx *sql.Tx, req AppendRequest, requestHash string) (Event, bool, error) {
	var storedHash, eventID string
	var actor sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT request_hash, event_id, actor_user_id FROM idempotency_keys WHERE idempotency_key = ?`, req.IdempotencyKey).Scan(&storedHash, &eventID, &actor)
	if errorsIsNotFound(err) {
		return Event{}, false, nil
	}
	if err != nil {
		return Event{}, false, err
	}
	if storedHash != requestHash || actor.String != nullableStringValue(req.ActorUserID) {
		return Event{}, false, ErrIdempotency
	}
	event, err := scanEvent(tx.QueryRowContext(ctx, `SELECT seq, event_id, aggregate_type, aggregate_id, aggregate_version, event_type, actor_user_id, occurred_at, recorded_at, request_id, payload_json, prev_hash, event_hash FROM domain_events WHERE event_id = ?`, eventID))
	if err != nil {
		return Event{}, false, err
	}
	return event, true, nil
}

func requestFingerprint(req AppendRequest, payload []byte) string {
	actor := nullableStringValue(req.ActorUserID)
	normalized := normalizeFingerprintPayload(payload)
	raw := fmt.Sprintf("%s\n%s\n%s\n%d\n%s\n%s", req.AggregateType, req.AggregateID, req.EventType, req.ExpectedVersion, actor, normalized)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeFingerprintPayload(payload []byte) []byte {
	var value any
	if err := json.Unmarshal(payload, &value); err != nil {
		return payload
	}
	stripVolatileFingerprintFields(value)
	normalized, err := json.Marshal(value)
	if err != nil {
		return payload
	}
	return normalized
}

func stripVolatileFingerprintFields(value any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			switch key {
			case "createdAt", "updatedAt", "changedAt", "passwordChangedAt", "assignedAt", "retiredAt", "archivedAt", "confirmedAt", "completedAt", "dueDate":
				delete(typed, key)
			default:
				stripVolatileFingerprintFields(child)
			}
		}
	case []any:
		for _, child := range typed {
			stripVolatileFingerprintFields(child)
		}
	}
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
