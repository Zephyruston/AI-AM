package workflow

import (
	"context"
	"database/sql"
	"errors"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

func (s *Service) ListNotifications(ctx context.Context, userID string) ([]Notification, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, type, title, body, link, dedupe_key, read_at, created_at FROM notifications WHERE user_id = ? ORDER BY created_at DESC LIMIT 200`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notifications := make([]Notification, 0)
	for rows.Next() {
		notification, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, notification)
	}
	return notifications, rows.Err()
}

func (s *Service) MarkNotificationRead(ctx context.Context, principal *auth.Principal, notificationID string) error {
	if principal == nil {
		return auth.ErrUnauthorized
	}
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT user_id FROM notifications WHERE id = ?`, notificationID).Scan(&owner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return auth.ErrNotFound
		}
		return err
	}
	if owner != principal.UserID {
		return auth.ErrForbidden
	}
	version, err := s.aggregateVersion(ctx, nil, "notification", notificationID)
	if err != nil {
		return err
	}
	return s.append(ctx, principal, "notification", notificationID, "NotificationRead", version, notificationReadPayload{NotificationID: notificationID})
}

func (s *Service) issueNotification(ctx context.Context, userID, notificationType, title, body, link, dedupeKey string) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications WHERE dedupe_key = ?`, dedupeKey).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}
	notificationID := eventstore.NewID(ctx, "notification:"+userID+":"+dedupeKey)
	payload := notificationIssuedPayload{NotificationID: notificationID, UserID: userID, Type: notificationType, Title: title, Body: body, Link: link, DedupeKey: dedupeKey}
	return s.appendSystem(ctx, "notification", notificationID, "NotificationIssued", 0, payload)
}

func (s *Service) adminUserIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM users WHERE role = 'admin' AND status = 'active' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func scanNotification(row scanner) (Notification, error) {
	var notification Notification
	var readAt sql.NullString
	var createdAt string
	if err := row.Scan(&notification.ID, &notification.UserID, &notification.Type, &notification.Title, &notification.Body, &notification.Link, &notification.DedupeKey, &readAt, &createdAt); err != nil {
		return Notification{}, err
	}
	if readAt.Valid {
		value := parseTime(readAt.String)
		notification.ReadAt = &value
	}
	notification.CreatedAt = parseTime(createdAt)
	return notification, nil
}

func (s *Service) aggregateVersion(ctx context.Context, tx *sql.Tx, aggregateType, aggregateID string) (int, error) {
	if tx != nil {
		return s.aggregateVersionTx(ctx, tx, aggregateType, aggregateID)
	}
	var version int
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(aggregate_version), 0) FROM domain_events WHERE aggregate_type = ? AND aggregate_id = ?`, aggregateType, aggregateID).Scan(&version)
	return version, err
}

func (s *Service) aggregateVersionTx(ctx context.Context, tx *sql.Tx, aggregateType, aggregateID string) (int, error) {
	var version int
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(aggregate_version), 0) FROM domain_events WHERE aggregate_type = ? AND aggregate_id = ?`, aggregateType, aggregateID).Scan(&version)
	return version, err
}
