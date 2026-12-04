package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"aiam/internal/eventstore"
	"github.com/google/uuid"
)

func (s *Service) Authenticate(ctx context.Context, username, password, ip string) (LoginResult, error) {
	if username == "" || len(username) > 64 || len(password) > 1024 {
		return LoginResult{}, ErrInvalidCredentials
	}
	key := ip + "|" + username
	now := time.Now().UTC()
	if !s.limiter.Allow(key, now) {
		return LoginResult{}, ErrRateLimited
	}
	row := s.db.QueryRowContext(ctx, `SELECT u.id, u.username, u.display_name, u.role, u.status, u.employee_id, u.version, a.password_hash
		FROM users u JOIN auth_credentials a ON a.user_id = u.id WHERE u.username = ?`, username)
	var userID, displayName, role, status, passwordHash string
	var employeeID sql.NullString
	var version int
	if err := row.Scan(&userID, &username, &displayName, &role, &status, &employeeID, &version, &passwordHash); err != nil {
		s.limiter.Failure(key, now)
		if err := s.recordLoginAudit(ctx, "unknown", "LoginFailed", nil, map[string]any{"username": username, "reason": "not_found", "ip": ip}); err != nil {
			return LoginResult{}, err
		}
		return LoginResult{}, ErrInvalidCredentials
	}
	valid, err := VerifyPassword(password, passwordHash)
	if err != nil || !valid || status != "active" {
		s.limiter.Failure(key, now)
		reason := "bad_password"
		if status != "active" {
			reason = "disabled"
		}
		if err := s.recordLoginAudit(ctx, userID, "LoginFailed", nil, map[string]any{"username": username, "reason": reason, "ip": ip}); err != nil {
			return LoginResult{}, err
		}
		return LoginResult{}, ErrInvalidCredentials
	}
	s.limiter.Reset(key)
	actor := userID
	if err := s.recordLoginAudit(ctx, userID, "LoginSucceeded", &actor, map[string]any{"username": username, "ip": ip}); err != nil {
		return LoginResult{}, err
	}
	principal := Principal{UserID: userID, Username: username, DisplayName: displayName, Role: role}
	if employeeID.Valid {
		value := employeeID.String
		principal.EmployeeID = &value
	}
	sessionToken, csrfToken, expiresAt, err := s.createSession(ctx, userID)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Principal: principal, SessionToken: sessionToken, CSRFToken: csrfToken, ExpiresAt: expiresAt}, nil
}

func (s *Service) ValidateSession(ctx context.Context, token string) (*Principal, error) {
	if token == "" {
		return nil, ErrUnauthorized
	}
	row := s.db.QueryRowContext(ctx, `SELECT s.id, s.expires_at, u.id, u.username, u.display_name, u.role, u.status, u.employee_id
		FROM auth_sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ?`, hashToken(token))
	var sessionID, expiresAt, userID, username, displayName, role, status string
	var employeeID sql.NullString
	if err := row.Scan(&sessionID, &expiresAt, &userID, &username, &displayName, &role, &status, &employeeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	expiry, err := time.Parse(time.RFC3339Nano, expiresAt)
	if err != nil || !expiry.After(time.Now().UTC()) || status != "active" {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE id = ?`, sessionID)
		return nil, ErrUnauthorized
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE auth_sessions SET last_seen_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339Nano), sessionID)
	principal := &Principal{SessionID: sessionID, UserID: userID, Username: username, DisplayName: displayName, Role: role}
	if employeeID.Valid {
		value := employeeID.String
		principal.EmployeeID = &value
	}
	return principal, nil
}

func (s *Service) RotateCSRF(ctx context.Context, sessionID string) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE auth_sessions SET csrf_hash = ? WHERE id = ?`, hashToken(token), sessionID)
	return token, err
}

func (s *Service) ValidateCSRF(ctx context.Context, sessionID, token string) bool {
	if token == "" {
		return false
	}
	var stored string
	if err := s.db.QueryRowContext(ctx, `SELECT csrf_hash FROM auth_sessions WHERE id = ?`, sessionID).Scan(&stored); err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(hashToken(token))) == 1
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash = ?`, hashToken(token))
	return err
}

func (s *Service) createSession(ctx context.Context, userID string) (string, string, time.Time, error) {
	token, err := randomToken()
	if err != nil {
		return "", "", time.Time{}, err
	}
	csrfToken, err := randomToken()
	if err != nil {
		return "", "", time.Time{}, err
	}
	sessionID := uuid.NewString()
	expiresAt := time.Now().UTC().Add(s.sessionTTL)
	_, _ = s.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE expires_at < ?`, time.Now().UTC().Format(time.RFC3339Nano))
	_, err = s.db.ExecContext(ctx, `INSERT INTO auth_sessions(id, user_id, token_hash, csrf_hash, expires_at, created_at, last_seen_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sessionID, userID, hashToken(token), hashToken(csrfToken), expiresAt.Format(time.RFC3339Nano), time.Now().UTC().Format(time.RFC3339Nano), time.Now().UTC().Format(time.RFC3339Nano))
	return token, csrfToken, expiresAt, err
}

func (s *Service) recordLoginAudit(ctx context.Context, aggregateID, eventType string, actor *string, payload any) error {
	return s.store.Transact(ctx, func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(aggregate_version), 0) FROM domain_events WHERE aggregate_type = 'auth' AND aggregate_id = ?`, aggregateID).Scan(&version); err != nil {
			return err
		}
		_, _, err := s.store.AppendTx(ctx, tx, eventstore.AppendRequest{AggregateType: "auth", AggregateID: aggregateID, EventType: eventType, ExpectedVersion: version, ActorUserID: actor, IdempotencyKey: uuid.NewString(), Payload: payload})
		return err
	})
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
