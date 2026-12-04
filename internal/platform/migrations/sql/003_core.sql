CREATE TABLE employees (
	id TEXT PRIMARY KEY,
	employee_no TEXT NOT NULL DEFAULT '',
	full_name TEXT NOT NULL,
	department TEXT NOT NULL DEFAULT '',
	position TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','offboarded')),
	hire_date TEXT,
	leave_date TEXT,
	user_id TEXT,
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX idx_employees_no ON employees(employee_no) WHERE employee_no <> '';
CREATE INDEX idx_employees_status ON employees(status);

CREATE TABLE devices (
	id TEXT PRIMARY KEY,
	asset_tag TEXT NOT NULL UNIQUE,
	hostname TEXT NOT NULL DEFAULT '',
	serial_number TEXT NOT NULL DEFAULT '',
	os_name TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','retired')),
	assigned_employee_id TEXT,
	assigned_at TEXT,
	retired_at TEXT,
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE accounts (
	id TEXT PRIMARY KEY,
	tool TEXT NOT NULL,
	plan_name TEXT NOT NULL DEFAULT '',
	account_identifier TEXT NOT NULL,
	owner_employee_id TEXT,
	payer_employee_id TEXT,
	billing_cycle TEXT NOT NULL DEFAULT 'monthly' CHECK (billing_cycle IN ('monthly','quarterly','yearly')),
	budget_monthly_fen INTEGER NOT NULL DEFAULT 0 CHECK (budget_monthly_fen >= 0),
	start_date TEXT,
	renewal_date TEXT,
	status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','archived')),
	credential_ref TEXT NOT NULL DEFAULT '',
	last_usage_confirmed_at TEXT,
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	archived_at TEXT,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX idx_accounts_tool_identifier ON accounts(tool, account_identifier);
CREATE INDEX idx_accounts_status_renewal ON accounts(status, renewal_date);
CREATE INDEX idx_accounts_tool_plan ON accounts(tool, plan_name);

CREATE TABLE account_assignments (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	employee_id TEXT NOT NULL REFERENCES employees(id),
	valid_from TEXT NOT NULL,
	valid_to TEXT,
	note TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX idx_assignments_active ON account_assignments(account_id, employee_id) WHERE valid_to IS NULL;
CREATE INDEX idx_assignments_employee ON account_assignments(employee_id, valid_to);

CREATE TABLE account_device_logins (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	device_id TEXT NOT NULL REFERENCES devices(id),
	employee_id TEXT NOT NULL REFERENCES employees(id),
	logged_in_at TEXT NOT NULL,
	logged_out_at TEXT,
	last_seen_at TEXT,
	note TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX idx_logins_active ON account_device_logins(account_id, device_id, employee_id) WHERE logged_out_at IS NULL;
CREATE INDEX idx_logins_account ON account_device_logins(account_id, logged_out_at);
CREATE INDEX idx_logins_employee ON account_device_logins(employee_id, logged_out_at);

CREATE TABLE payments (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	amount_fen INTEGER NOT NULL CHECK (amount_fen >= 0),
	paid_on TEXT NOT NULL,
	service_start TEXT,
	service_end TEXT,
	status TEXT NOT NULL DEFAULT 'paid' CHECK (status IN ('paid','voided')),
	note TEXT NOT NULL DEFAULT '',
	receipt_ref TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX idx_payments_account ON payments(account_id, paid_on);
CREATE INDEX idx_payments_month ON payments(paid_on, status);

CREATE TABLE payment_cost_allocations (
	id TEXT PRIMARY KEY,
	payment_id TEXT NOT NULL REFERENCES payments(id),
	employee_id TEXT NOT NULL REFERENCES employees(id),
	amount_fen INTEGER NOT NULL,
	is_override INTEGER NOT NULL DEFAULT 0,
	note TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE(payment_id, employee_id)
);

CREATE TABLE monthly_budget_allocations (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	period_month TEXT NOT NULL,
	employee_id TEXT NOT NULL REFERENCES employees(id),
	amount_fen INTEGER NOT NULL,
	is_override INTEGER NOT NULL DEFAULT 0,
	note TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE(account_id, period_month, employee_id)
);

CREATE TABLE account_flags (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	flag_key TEXT NOT NULL UNIQUE,
	flag_type TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','resolved')),
	details_json TEXT NOT NULL DEFAULT '{}',
	raised_at TEXT NOT NULL,
	resolved_at TEXT
);

CREATE INDEX idx_account_flags_active ON account_flags(status, flag_type);

CREATE TABLE duplicate_dismissals (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL REFERENCES accounts(id),
	candidate_key TEXT NOT NULL,
	note TEXT NOT NULL DEFAULT '',
	created_by TEXT,
	created_at TEXT NOT NULL,
	UNIQUE(account_id, candidate_key)
);
