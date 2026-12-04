package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"aiam/internal/eventstore"
	"aiam/internal/projection"
)

func RegisterProjection(projector *projection.Projector) {
	projector.Register("RoleTemplateCreated", projectRoleTemplateCreated)
	projector.Register("RoleTemplateUpdated", projectRoleTemplateUpdated)
	projector.Register("LifecycleTasksGenerated", projectLifecycleTasksGenerated)
	projector.Register("TaskAssigned", projectTaskAssigned)
	projector.Register("TaskStatusChanged", projectTaskStatusChanged)
	projector.Register("NotificationIssued", projectNotificationIssued)
	projector.Register("NotificationRead", projectNotificationRead)
	projector.Register("AccountFlagRaised", projectAccountFlagRaised)
	projector.Register("AccountFlagResolved", projectAccountFlagResolved)
}

func projectRoleTemplateCreated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload roleTemplateCreatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if err := insertRoleTemplate(ctx, tx, event, payload.TemplateID, payload.Name, payload.Description, payload.IsActive, payload.Items, true); err != nil {
		return err
	}
	return nil
}

func projectRoleTemplateUpdated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload roleTemplateUpdatedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE role_templates SET name = ?, description = ?, is_active = ?, updated_at = ?, version = ? WHERE id = ?`,
		payload.Name, payload.Description, boolInt(payload.IsActive), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.TemplateID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM role_template_items WHERE template_id = ?`, payload.TemplateID); err != nil {
		return err
	}
	return insertRoleTemplateItems(ctx, tx, payload.TemplateID, payload.Items)
}

func insertRoleTemplate(ctx context.Context, tx *sql.Tx, event eventstore.Event, id, name, description string, active bool, items []roleTemplateItemPayload, create bool) error {
	if create {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_templates(id, name, description, is_active, created_at, updated_at, version) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			id, name, description, boolInt(active), event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion); err != nil {
			return err
		}
	}
	return insertRoleTemplateItems(ctx, tx, id, items)
}

func insertRoleTemplateItems(ctx context.Context, tx *sql.Tx, templateID string, items []roleTemplateItemPayload) error {
	for _, item := range items {
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_template_items(id, template_id, tool, plan_name, strategy, task_title, instructions, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			item.ID, templateID, item.Tool, item.PlanName, item.Strategy, item.TaskTitle, item.Instructions, item.SortOrder); err != nil {
			return err
		}
	}
	return nil
}

func projectLifecycleTasksGenerated(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload lifecycleTasksGeneratedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	for _, task := range payload.Tasks {
		if _, err := tx.ExecContext(ctx, `INSERT INTO lifecycle_tasks(id, employee_id, account_id, cycle, task_type, title, instructions, assignee_user_id, due_date, status, completion_note, completed_at, created_at, updated_at, version)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'open', '', NULL, ?, ?, 1)`, task.ID, task.EmployeeID, nullableString(task.AccountID), task.Cycle, task.TaskType, task.Title, task.Instructions,
			nullableString(task.AssigneeUserID), nullableString(task.DueDate), event.RecordedAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano)); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE employees SET updated_at = ?, version = ? WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), event.AggregateVersion, payload.EmployeeID)
	return err
}

func projectTaskAssigned(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload taskAssignedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE lifecycle_tasks SET assignee_user_id = ?, updated_at = ?, version = version + 1 WHERE id = ?`, nullableString(payload.AssigneeUserID), event.RecordedAt.Format(time.RFC3339Nano), payload.TaskID)
	return err
}

func projectTaskStatusChanged(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload taskStatusChangedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	var completedAt any
	if payload.CompletedAt != nil {
		completedAt = payload.CompletedAt.Format(time.RFC3339Nano)
	}
	_, err := tx.ExecContext(ctx, `UPDATE lifecycle_tasks SET status = ?, completion_note = ?, completed_at = ?, updated_at = ?, version = version + 1 WHERE id = ?`,
		payload.Status, payload.CompletionNote, completedAt, event.RecordedAt.Format(time.RFC3339Nano), payload.TaskID)
	return err
}

func projectNotificationIssued(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload notificationIssuedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO notifications(id, user_id, type, title, body, link, dedupe_key, read_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?)`,
		payload.NotificationID, payload.UserID, payload.Type, payload.Title, payload.Body, payload.Link, payload.DedupeKey, event.RecordedAt.Format(time.RFC3339Nano))
	return err
}

func projectNotificationRead(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload notificationReadPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE notifications SET read_at = COALESCE(read_at, ?) WHERE id = ?`, event.RecordedAt.Format(time.RFC3339Nano), payload.NotificationID)
	return err
}

func projectAccountFlagRaised(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload accountFlagRaisedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	details, err := json.Marshal(payload.Details)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO account_flags(id, account_id, flag_key, flag_type, status, details_json, raised_at, resolved_at)
		VALUES (?, ?, ?, ?, 'active', ?, ?, NULL)
		ON CONFLICT(flag_key) DO UPDATE SET status = 'active', details_json = excluded.details_json, raised_at = excluded.raised_at, resolved_at = NULL`,
		payload.FlagID, payload.AccountID, payload.FlagKey, payload.FlagType, string(details), event.RecordedAt.Format(time.RFC3339Nano))
	return err
}

func projectAccountFlagResolved(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	var payload accountFlagResolvedPayload
	if err := event.PayloadMap(&payload); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE account_flags SET status = 'resolved', resolved_at = ? WHERE account_id = ? AND flag_key = ?`, event.RecordedAt.Format(time.RFC3339Nano), payload.AccountID, payload.FlagKey)
	return err
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
