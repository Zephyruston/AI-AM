package eventstore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Event struct {
	Seq              int64           `json:"seq"`
	EventID          string          `json:"eventId"`
	AggregateType    string          `json:"aggregateType"`
	AggregateID      string          `json:"aggregateId"`
	AggregateVersion int             `json:"aggregateVersion"`
	EventType        string          `json:"eventType"`
	ActorUserID      *string         `json:"actorUserId,omitempty"`
	OccurredAt       time.Time       `json:"occurredAt"`
	RecordedAt       time.Time       `json:"recordedAt"`
	RequestID        string          `json:"requestId"`
	Payload          json.RawMessage `json:"payload"`
	PrevHash         string          `json:"prevHash"`
	EventHash        string          `json:"eventHash"`
}

type Projector interface {
	Apply(ctx context.Context, tx *sql.Tx, event Event) error
	Reset(ctx context.Context, tx *sql.Tx) error
}

func NewEvent(seq int64, aggregateType, aggregateID, eventType string, version int, actor *string, occurredAt time.Time, requestID string, payload json.RawMessage, prevHash string) Event {
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	event := Event{
		Seq:              seq,
		EventID:          newUUID(),
		AggregateType:    aggregateType,
		AggregateID:      aggregateID,
		AggregateVersion: version,
		EventType:        eventType,
		ActorUserID:      actor,
		OccurredAt:       occurredAt.UTC(),
		RecordedAt:       time.Now().UTC(),
		RequestID:        requestID,
		Payload:          payload,
		PrevHash:         prevHash,
	}
	event.EventHash = event.Hash()
	return event
}

func (e Event) PayloadMap(target any) error {
	return json.Unmarshal(e.Payload, target)
}

func (e Event) Hash() string {
	actor := ""
	if e.ActorUserID != nil {
		actor = *e.ActorUserID
	}
	canonical := strings.Join([]string{
		fmt.Sprintf("%d", e.Seq),
		e.EventID,
		e.AggregateType,
		e.AggregateID,
		fmt.Sprintf("%d", e.AggregateVersion),
		e.EventType,
		actor,
		e.OccurredAt.UTC().Format(time.RFC3339Nano),
		e.RecordedAt.UTC().Format(time.RFC3339Nano),
		e.RequestID,
		string(e.Payload),
		e.PrevHash,
	}, "\n")
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

func GenesisHash() string {
	return strings.Repeat("0", 64)
}
