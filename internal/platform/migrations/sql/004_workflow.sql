CREATE TABLE role_templates (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	description TEXT NOT NULL DEFAULT '',
	is_active INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE role_template_items (
	id TEXT PRIMARY KEY,
	template_id TEXT NOT NULL REFERENCES role_templates(id),
	tool TEXT NOT NULL,
	plan_name TEXT NOT NULL DEFAULT '',
	strategy TEXT NOT NULL DEFAULT 'reuse_or_create' CHECK (strategy IN ('reuse_or_create','reuse_only','create_new')),
	task_title TEXT NOT NULL,
	instructions TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_template_items ON role_template_items(template_id, sort_order);

CREATE TABLE lifecycle_tasks (
	id TEXT PRIMARY KEY,
	employee_id TEXT NOT NULL REFERENCES employees(id),
	account_id TEXT REFERENCES accounts(id),
	cycle TEXT NOT NULL CHECK (cycle IN ('onboarding','offboarding')),
	task_type TEXT NOT NULL,
	title TEXT NOT NULL,
	instructions TEXT NOT NULL DEFAULT '',
	assignee_user_id TEXT,
	due_date TEXT,
	status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','in_progress','completed','cancelled')),
	completion_note TEXT NOT NULL DEFAULT '',
	completed_at TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX idx_tasks_employee ON lifecycle_tasks(employee_id, cycle, status);
CREATE INDEX idx_tasks_assignee ON lifecycle_tasks(assignee_user_id, status);
CREATE INDEX idx_tasks_due ON lifecycle_tasks(due_date, status);

CREATE TABLE notifications (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	type TEXT NOT NULL,
	title TEXT NOT NULL,
	body TEXT NOT NULL DEFAULT '',
	link TEXT NOT NULL DEFAULT '',
	dedupe_key TEXT NOT NULL UNIQUE,
	read_at TEXT,
	created_at TEXT NOT NULL
);

CREATE INDEX idx_notifications_user ON notifications(user_id, read_at, created_at);

CREATE TABLE settings (
	key TEXT PRIMARY KEY,
	value_json TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

INSERT INTO settings(key, value_json, updated_at) VALUES
	('renewal_reminder_days', '[30,14,7,3]', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
	('idle_after_days', '60', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
	('lifecycle_due_days', '7', strftime('%Y-%m-%dT%H:%M:%fZ','now'));
