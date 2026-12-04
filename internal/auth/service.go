package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"aiam/internal/eventstore"
)

type Service struct {
	db         *sql.DB
	store      *eventstore.Store
	sessionTTL time.Duration
	limiter    *loginLimiter
}

func New(db *sql.DB, store *eventstore.Store, sessionTTL time.Duration) *Service {
	return &Service{db: db, store: store, sessionTTL: sessionTTL, limiter: newLoginLimiter()}
}

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,32}$`)

func validateCredentials(username, displayName, password string) error {
	if !usernamePattern.MatchString(username) {
		return fmt.Errorf("%w: username must be 3-32 letters, digits, dot, underscore or hyphen", ErrValidation)
	}
	if strings.TrimSpace(displayName) == "" {
		return fmt.Errorf("%w: display name is required", ErrValidation)
	}
	if len(password) < 10 {
		return fmt.Errorf("%w: password must be at least 10 characters", ErrValidation)
	}
	return nil
}

func requireAdmin(principal *Principal) error {
	if principal == nil {
		return ErrUnauthorized
	}
	if principal.Role != RoleAdmin {
		return ErrForbidden
	}
	return nil
}

func (s *Service) BootstrapAdmin(ctx context.Context, username, displayName, password string) error {
	if err := validateCredentials(username, displayName, password); err != nil {
		return err
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}
	userID := eventstore.NewID(ctx, "user")
	payload := userCreatedPayload{UserID: userID, Username: username, DisplayName: displayName, Role: RoleAdmin, PasswordChangedAt: time.Now().UTC()}
	return s.store.Transact(ctx, func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return ErrAlreadyInitialized
		}
		_, _, err := s.store.AppendTx(ctx, tx, eventstore.AppendRequest{
			AggregateType: "user", AggregateID: userID, EventType: "UserCreated", IdempotencyKey: eventstore.CommandKey(ctx, "user", userID, "UserCreated"),
			Payload: payload,
			AfterApply: func(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
				_, err := tx.ExecContext(ctx, `INSERT INTO auth_credentials(user_id, password_hash, updated_at) VALUES (?, ?, ?)`, userID, passwordHash, time.Now().UTC().Format(time.RFC3339Nano))
				return err
			},
		})
		return err
	})
}

func (s *Service) CreateUser(ctx context.Context, principal *Principal, input CreateUserInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	if err := validateCredentials(input.Username, input.DisplayName, input.Password); err != nil {
		return "", err
	}
	if input.Role != RoleAdmin && input.Role != RoleEmployee {
		return "", fmt.Errorf("%w: invalid role", ErrValidation)
	}
	if input.EmployeeID != nil {
		if err := s.ensureEmployee(ctx, *input.EmployeeID); err != nil {
			return "", err
		}
	}
	passwordHash, err := HashPassword(input.Password)
	if err != nil {
		return "", err
	}
	userID := eventstore.NewID(ctx, "user")
	payload := userCreatedPayload{UserID: userID, Username: input.Username, DisplayName: input.DisplayName, Role: input.Role, EmployeeID: input.EmployeeID, PasswordChangedAt: time.Now().UTC()}
	_, _, err = s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: "user", AggregateID: userID, EventType: "UserCreated", ActorUserID: &principal.UserID,
		IdempotencyKey: eventstore.CommandKey(ctx, "user", userID, "UserCreated"), Payload: payload,
		AfterApply: func(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO auth_credentials(user_id, password_hash, updated_at) VALUES (?, ?, ?)`, userID, passwordHash, time.Now().UTC().Format(time.RFC3339Nano))
			return err
		},
	})
	return userID, err
}

func (s *Service) UpdateUser(ctx context.Context, principal *Principal, userID string, input UpdateUserInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	if strings.TrimSpace(input.DisplayName) == "" {
		return fmt.Errorf("%w: display name is required", ErrValidation)
	}
	if input.Role != RoleAdmin && input.Role != RoleEmployee {
		return fmt.Errorf("%w: invalid role", ErrValidation)
	}
	if input.Status != "active" && input.Status != "disabled" {
		return fmt.Errorf("%w: invalid status", ErrValidation)
	}
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != user.Version {
		return fmt.Errorf("%w: expected version %d, current %d", eventstore.ErrVersionConflict, input.ExpectedVersion, user.Version)
	}
	if input.EmployeeID != nil {
		if err := s.ensureEmployee(ctx, *input.EmployeeID); err != nil {
			return err
		}
	}
	if userID == principal.UserID && (input.Role != RoleAdmin || input.Status != "active") {
		return fmt.Errorf("%w: cannot demote or disable the current administrator", ErrValidation)
	}
	payload := userUpdatedPayload{UserID: userID, DisplayName: input.DisplayName, Role: input.Role, EmployeeID: input.EmployeeID, Status: input.Status}
	_, _, err = s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: "user", AggregateID: userID, EventType: "UserUpdated", ExpectedVersion: user.Version,
		ActorUserID: &principal.UserID, IdempotencyKey: eventstore.CommandKey(ctx, "user", userID, "UserUpdated"), Payload: payload,
	})
	return err
}

func (s *Service) ResetPassword(ctx context.Context, username, password string) error {
	if len(password) < 10 {
		return fmt.Errorf("%w: password must be at least 10 characters", ErrValidation)
	}
	user, err := s.GetUserByUsername(ctx, username)
	if err != nil {
		return err
	}
	passwordHash, err := HashPassword(password)
	if err != nil {
		return err
	}
	payload := passwordChangedPayload{UserID: user.ID, ChangedAt: time.Now().UTC()}
	_, _, err = s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: "user", AggregateID: user.ID, EventType: "PasswordChanged", ExpectedVersion: user.Version,
		IdempotencyKey: eventstore.CommandKey(ctx, "user", user.ID, "PasswordChanged"), Payload: payload,
		AfterApply: func(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO auth_credentials(user_id, password_hash, updated_at) VALUES (?, ?, ?)
				ON CONFLICT(user_id) DO UPDATE SET password_hash = excluded.password_hash, updated_at = excluded.updated_at`, user.ID, passwordHash, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id = ?`, user.ID)
			return err
		},
	})
	return err
}

func (s *Service) GetUser(ctx context.Context, userID string) (User, error) {
	user, err := scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, display_name, role, status, employee_id, password_changed_at, created_at, updated_at, version FROM users WHERE id = ?`, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

func (s *Service) GetUserByUsername(ctx context.Context, username string) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, display_name, role, status, employee_id, password_changed_at, created_at, updated_at, version FROM users WHERE username = ?`, username))
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, username, display_name, role, status, employee_id, password_changed_at, created_at, updated_at, version FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Service) ensureEmployee(ctx context.Context, employeeID string) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM employees WHERE id = ?`, employeeID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("%w: employee not found", ErrValidation)
	}
	return nil
}

func scanUser(row rowScanner) (User, error) {
	var user User
	var employeeID, passwordChangedAt sql.NullString
	var createdAt, updatedAt string
	if err := row.Scan(&user.ID, &user.Username, &user.DisplayName, &user.Role, &user.Status, &employeeID, &passwordChangedAt, &createdAt, &updatedAt, &user.Version); err != nil {
		return User{}, err
	}
	if employeeID.Valid {
		value := employeeID.String
		user.EmployeeID = &value
	}
	if passwordChangedAt.Valid {
		value, _ := time.Parse(time.RFC3339Nano, passwordChangedAt.String)
		user.PasswordChangedAt = &value
	}
	user.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	user.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	return user, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}
