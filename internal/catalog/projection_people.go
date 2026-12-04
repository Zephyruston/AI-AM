package catalog

import (
	"context"
	"database/sql"
	"time"

	"aiam/internal/eventstore"
)

func projectEmployeeCreated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload employeeCreatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO employees(id, employee_no, full_name, department, position, status, hire_date, user_id, role_template_id, notes, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, 'active', ?, NULL, ?, ?, ?, ?, ?)`, payload.EmployeeID, payload.EmployeeNo, payload.FullName, payload.Department, payload.Position,
		nullableString(payload.HireDate), nullableString(payload.RoleTemplateID), payload.Notes, event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion)
	return err
}

func projectEmployeeUpdated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload employeeUpdatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE employees SET employee_no = ?, full_name = ?, department = ?, position = ?, hire_date = ?, role_template_id = ?, notes = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.EmployeeNo, payload.FullName, payload.Department, payload.Position, nullableString(payload.HireDate), nullableString(payload.RoleTemplateID), payload.Notes, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.EmployeeID)
	return err
}

func projectEmployeeOffboarded(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload employeeOffboardedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE employees SET status = 'offboarded', leave_date = ?, updated_at = ?, version = ? WHERE id = ?`,
		nullableString(payload.LeaveDate), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.EmployeeID)
	return err
}

func projectDeviceCreated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload deviceCreatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO devices(id, asset_tag, hostname, serial_number, os_name, status, assigned_employee_id, assigned_at, retired_at, notes, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, 'active', NULL, NULL, NULL, ?, ?, ?, ?)`, payload.DeviceID, payload.AssetTag, payload.Hostname, payload.SerialNumber, payload.OSName,
		payload.Notes, event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion)
	return err
}

func projectDeviceAssigned(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload deviceAssignedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE devices SET assigned_employee_id = ?, assigned_at = ?, status = 'active', retired_at = NULL, updated_at = ?, version = ? WHERE id = ?`,
		nullableString(payload.EmployeeID), nullableString(payload.AssignedAt), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.DeviceID)
	return err
}

func projectDeviceRetired(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload deviceRetiredPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE devices SET status = 'retired', assigned_employee_id = NULL, retired_at = ?, updated_at = ?, version = ? WHERE id = ?`,
		nullableString(payload.RetiredAt), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.DeviceID)
	return err
}
