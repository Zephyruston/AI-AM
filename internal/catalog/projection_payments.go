package catalog

import (
	"context"
	"database/sql"
	"time"

	"aiam/internal/eventstore"
	"github.com/google/uuid"
)

func projectPaymentRecorded(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload paymentRecordedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO payments(id, account_id, amount_fen, paid_on, service_start, service_end, status, note, receipt_ref, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, 'paid', ?, ?, ?, ?, 1)`, payload.PaymentID, payload.AccountID, payload.AmountFen, payload.PaidOn, nullableString(payload.ServiceStart), nullableString(payload.ServiceEnd),
		payload.Note, payload.ReceiptRef, event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return insertPaymentAllocations(ctx, tx, payload.PaymentID, payload.Allocations, event.RecordedAt, false)
}

func projectPaymentVoided(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload paymentVoidedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE payments SET status = 'voided', updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.PaymentID)
	return err
}

func projectPaymentAllocationOverridden(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload paymentAllocationOverriddenPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM payment_cost_allocations WHERE payment_id = ?`, payload.PaymentID); err != nil {
		return err
	}
	if err := insertPaymentAllocations(ctx, tx, payload.PaymentID, payload.Allocations, event.RecordedAt, true); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE payments SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.PaymentID)
	return err
}

func projectBudgetAllocationOverridden(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload budgetAllocationOverriddenPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM monthly_budget_allocations WHERE account_id = ? AND period_month = ?`, payload.AccountID, payload.PeriodMonth); err != nil {
		return err
	}
	for _, allocation := range payload.Allocations {
		if _, err := tx.ExecContext(ctx, `INSERT INTO monthly_budget_allocations(id, account_id, period_month, employee_id, amount_fen, is_override, note, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?)`, uuid.NewString(), payload.AccountID, payload.PeriodMonth, allocation.EmployeeID, allocation.AmountFen, allocation.Note, event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.AccountID)
	return err
}

func insertPaymentAllocations(ctx context.Context, tx *sql.Tx, paymentID string, allocations []AllocationInput, at time.Time, isOverride bool) error {
	for _, allocation := range allocations {
		override := 0
		if isOverride {
			override = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO payment_cost_allocations(id, payment_id, employee_id, amount_fen, is_override, note, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, uuid.NewString(), paymentID, allocation.EmployeeID, allocation.AmountFen, override, allocation.Note, at.Format(time.RFC3339Nano), at.Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	return nil
}
