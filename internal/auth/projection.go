package auth

import (
	"context"
	"database/sql"
	"time"

	"aiam/internal/eventstore"
	"aiam/internal/projection"
)

type userCreatedPayload struct {
	UserID            string    `json:"userId"`
	Username          string    `json:"username"`
	DisplayName       string    `json:"displayName"`
	Role              string    `json:"role"`
	EmployeeID        *string   `json:"employeeId"`
	PasswordChangedAt time.Time `json:"passwordChangedAt"`
}

type userUpdatedPayload struct {
	UserID      string  `json:"userId"`
	DisplayName string  `json:"displayName"`
	Role        string  `json:"role"`
	EmployeeID  *string `json:"employeeId"`
	Status      string  `json:"status"`
}

type passwordChangedPayload struct {
	UserID    string    `json:"userId"`
	ChangedAt time.Time `json:"changedAt"`
}

func RegisterProjection(projector *projection.Projector) {
	projector.Register("UserCreated", projectUserCreated)
	projector.Register("UserUpdated", projectUserUpdated)
	projector.Register("UserDisabled", projectUserDisabled)
	projector.Register("PasswordChanged", projectPasswordChanged)
	projector.Register("LoginSucceeded", projectNoop)
	projector.Register("LoginFailed", projectNoop)
}

func projectUserCreated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload userCreatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO users(id, username, display_name, role, status, employee_id, password_changed_at, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, 'active', ?, ?, ?, ?, ?)`, payload.UserID, payload.Username, payload.DisplayName, payload.Role,
		nullableString(payload.EmployeeID), payload.PasswordChangedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion)
	return err
}

func projectUserUpdated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload userUpdatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET display_name = ?, role = ?, employee_id = ?, status = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.DisplayName, payload.Role, nullableString(payload.EmployeeID), payload.Status, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.UserID)
	return err
}

func projectUserDisabled(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload struct {
		UserID string `json:"userId"`
	}
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET status = 'disabled', updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.UserID)
	return err
}

func projectPasswordChanged(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload passwordChangedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET password_changed_at = ?, updated_at = ?, version = ? WHERE id = ?`, payload.ChangedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.UserID)
	return err
}

func projectNoop(context.Context, *sql.Tx, eventstore.Event) error { return nil }

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
