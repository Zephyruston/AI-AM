CREATE TABLE domain_events (
	seq INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id TEXT NOT NULL UNIQUE,
	aggregate_type TEXT NOT NULL,
	aggregate_id TEXT NOT NULL,
	aggregate_version INTEGER NOT NULL,
	event_type TEXT NOT NULL,
	actor_user_id TEXT,
	occurred_at TEXT NOT NULL,
	recorded_at TEXT NOT NULL,
	request_id TEXT NOT NULL,
	payload_json TEXT NOT NULL,
	prev_hash TEXT NOT NULL,
	event_hash TEXT NOT NULL UNIQUE,
	UNIQUE(aggregate_type, aggregate_id, aggregate_version)
);

CREATE INDEX idx_domain_events_aggregate ON domain_events(aggregate_type, aggregate_id, aggregate_version);
CREATE INDEX idx_domain_events_type ON domain_events(event_type, seq);
CREATE INDEX idx_domain_events_actor ON domain_events(actor_user_id, seq);
CREATE INDEX idx_domain_events_occurred ON domain_events(occurred_at);

CREATE TABLE idempotency_keys (
	idempotency_key TEXT PRIMARY KEY,
	actor_user_id TEXT,
	request_hash TEXT NOT NULL,
	event_id TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE TABLE projection_meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TRIGGER domain_events_no_update
BEFORE UPDATE ON domain_events
BEGIN
	SELECT RAISE(ABORT, 'domain_events is append-only');
END;

CREATE TRIGGER domain_events_no_delete
BEFORE DELETE ON domain_events
BEGIN
	SELECT RAISE(ABORT, 'domain_events is append-only');
END;

CREATE VIEW audit_events AS
SELECT seq, event_id, aggregate_type, aggregate_id, aggregate_version, event_type,
	actor_user_id, occurred_at, recorded_at, request_id, payload_json, prev_hash, event_hash
FROM domain_events;
