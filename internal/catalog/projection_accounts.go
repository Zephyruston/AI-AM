package catalog

import (
	"context"
	"database/sql"
	"time"

	"aiam/internal/eventstore"
)

func projectAccountCreated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload accountCreatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO accounts(id, tool, plan_name, account_identifier, owner_employee_id, payer_employee_id, billing_cycle, budget_monthly_fen, start_date, renewal_date, status, credential_ref, last_usage_confirmed_at, notes, created_at, updated_at, archived_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, NULL, ?, ?, ?, NULL, ?)`, payload.AccountID, payload.Tool, payload.PlanName, payload.AccountIdentifier,
		nullableString(payload.OwnerEmployeeID), nullableString(payload.PayerEmployeeID), payload.BillingCycle, payload.BudgetMonthlyFen, nullableString(payload.StartDate), nullableString(payload.RenewalDate),
		payload.CredentialRef, payload.Notes, event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion)
	return err
}

func projectAccountUpdated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload accountUpdatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET tool = ?, plan_name = ?, account_identifier = ?, owner_employee_id = ?, payer_employee_id = ?, billing_cycle = ?, budget_monthly_fen = ?, start_date = ?, renewal_date = ?, credential_ref = ?, notes = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.Tool, payload.PlanName, payload.AccountIdentifier, nullableString(payload.OwnerEmployeeID), nullableString(payload.PayerEmployeeID), payload.BillingCycle, payload.BudgetMonthlyFen,
		nullableString(payload.StartDate), nullableString(payload.RenewalDate), payload.CredentialRef, payload.Notes, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectAccountArchived(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload accountArchivedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET status = 'archived', archived_at = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.ArchivedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectAssignmentGranted(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload assignmentGrantedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO account_assignments(id, account_id, employee_id, valid_from, valid_to, note, created_at, version)
		VALUES (?, ?, ?, ?, NULL, ?, ?, 1)`, payload.AssignmentID, payload.AccountID, payload.EmployeeID, payload.ValidFrom, payload.Note, event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectAssignmentRevoked(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload assignmentRevokedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE account_assignments SET valid_to = ?, version = version + 1 WHERE id = ? AND account_id = ?`, payload.RevokedAt, payload.AssignmentID, payload.AccountID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectDeviceLoginRecorded(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload deviceLoginRecordedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO account_device_logins(id, account_id, device_id, employee_id, logged_in_at, logged_out_at, last_seen_at, note, created_at, version)
		VALUES (?, ?, ?, ?, ?, NULL, ?, ?, ?, 1)`, payload.LoginID, payload.AccountID, payload.DeviceID, payload.EmployeeID, payload.LoggedInAt, payload.LoggedInAt, payload.Note, event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectDeviceLoginClosed(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload deviceLoginClosedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE account_device_logins SET logged_out_at = ?, version = version + 1 WHERE id = ? AND account_id = ?`, payload.LoggedOutAt, payload.LoginID, payload.AccountID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectUsageConfirmed(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload usageConfirmedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET last_usage_confirmed_at = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.ConfirmedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func projectDuplicateDismissed(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload duplicateDismissedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO duplicate_dismissals(id, account_id, candidate_key, note, created_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		event.EventID, payload.AccountID, payload.CandidateKey, payload.Note, nullableString(event.ActorUserID), event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}
